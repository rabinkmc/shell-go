package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var ExitErrorShell error = errors.New("Shell error exit")

func hasPipedStdin(cmd *Command) bool {
	_, ok := cmd.stdin.(*io.PipeReader)
	return ok
}

func drainStdin(cmd *Command) error {
	if hasPipedStdin(cmd) {
		_, err := io.Copy(io.Discard, cmd.stdin)
		return err
	}
	return nil
}

type BuiltinFunc func(ctx context.Context, cmd *Command) error

func (shell *Shell) handleEcho(
	ctx context.Context,
	cmd *Command,
) error {
	if err := drainStdin(cmd); err != nil {
		return err
	}
	fmt.Fprintln(cmd.stdout, strings.Join(cmd.args[1:], " "))
	return nil
}

func (shell *Shell) handleType(
	ctx context.Context,
	cmd *Command,
) error {
	if err := drainStdin(cmd); err != nil {
		return err
	}
	if len(cmd.args) < 2 {
		return errors.New("executable name required.")
	}
	name := cmd.args[1]
	_, is_builtin := shell.builtins[name]

	if is_builtin {
		fmt.Fprintf(cmd.stdout, "%s is a shell builtin\n", name)
		return nil
	}
	executable := shell.findExecutable(name)
	if executable == nil {
		return fmt.Errorf("%s: not found", name)
	}
	fmt.Fprintf(cmd.stdout, "%s is %s\n", name, executable.Path)
	return nil
}

func (shell *Shell) handlePwd(
	ctx context.Context,
	cmd *Command,
) error {
	if err := drainStdin(cmd); err != nil {
		return err
	}
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.stdout, wd)
	return nil
}

func (shell *Shell) handleCd(
	ctx context.Context,
	cmd *Command,
) error {
	if err := drainStdin(cmd); err != nil {
		return err
	}
	homepath := os.Getenv("HOME")
	if len(cmd.args) < 2 {
		return errors.New("path argument required.")
	}
	path := cmd.args[1]
	if path[0] == '~' {
		if len(path) == 1 {
			path = homepath
		} else {
			path = filepath.Join(os.Getenv("HOME"), path[1:])
		}
	}
	err := os.Chdir(path)
	if err != nil {
		return fmt.Errorf("cd: %s: No such file or directory", path)
	}
	return nil
}

func (shell *Shell) handleExit(
	ctx context.Context,
	cmd *Command,
) error {
	if err := drainStdin(cmd); err != nil {
		return err
	}
	write_file := os.Getenv("HISTFILE")
	if write_file == "" {
		return ExitErrorShell
	}
	file, err := filepath.Abs(write_file)
	if err != nil {
		return err
	}
	err = writeHistory(shell.history, file)
	if err != nil {
		return err
	}
	shell.historyAppendIndex[file] = len(shell.history)
	return ExitErrorShell
}
func readHistory(filepath string) ([]string, error) {
	path, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer path.Close()

	reader := bufio.NewReader(path)

	history := []string{}
	for {
		line, err := reader.ReadString('\n')
		if err == io.EOF {
			if len(line) > 0 {
				history = append(history, strings.TrimSpace(line))
			}
			break
		}
		if err != nil {
			return nil, err
		}
		if len(line) > 0 {
			history = append(history, strings.TrimSpace(line))
		}

	}
	return history, nil
}

func writeHistory(history []string, filepath string) error {
	file, err := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	defer writer.Flush()
	for _, line := range history {
		if _, err = writer.WriteString(line + "\n"); err != nil {
			return err
		}
	}
	return nil
}

func appendHistory(history []string, start int, filepath string) error {
	file, err := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	defer writer.Flush()
	for i := start; i < len(history); i++ {
		if _, err = writer.WriteString(history[i] + "\n"); err != nil {
			return err
		}
	}
	return nil
}

func (shell *Shell) handleHistory(
	ctx context.Context,
	cmd *Command,
) error {
	if err := drainStdin(cmd); err != nil {
		return err
	}
	hist_file := ""
	if len(cmd.args) == 3 && cmd.args[1] == "-r" {
		hist_file = cmd.args[2]
		hist, err := readHistory(hist_file)
		if err != nil {
			return err
		}
		shell.history = append(shell.history, hist...)
		return nil
	}
	if len(cmd.args) == 3 && cmd.args[1] == "-w" {
		write_file := cmd.args[2]
		file, err := filepath.Abs(write_file)
		if err != nil {
			return err
		}
		err = writeHistory(shell.history, file)
		if err != nil {
			return err
		}
		shell.historyAppendIndex[file] = len(shell.history)
		return nil
	}
	if len(cmd.args) == 3 && cmd.args[1] == "-a" {
		write_file := cmd.args[2]
		file, err := filepath.Abs(write_file)
		if err != nil {
			return err
		}
		start := shell.historyAppendIndex[file]
		err = appendHistory(shell.history, start, file)
		if err != nil {
			return err
		}
		shell.historyAppendIndex[file] = len(shell.history)
		return nil
	}
	limit := 0
	if len(cmd.args) == 2 {
		v, err := strconv.ParseInt(cmd.args[1], 10, 32)
		if err != nil {
			return err
		}
		limit = int(v)
	}
	if hist_file != "" {
	}
	start := 0
	if limit > 0 {
		start = max(0, len(shell.history)-limit)
	}
	for i := start; i < len(shell.history); i++ {
		fmt.Fprintf(cmd.stdout, "  %d %s\n", i+1, shell.history[i])
	}
	return nil
}
