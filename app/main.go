package main

import (
	"bufio"
	"bytes"
	"fmt"
	"golang.org/x/term"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	CTRLC = 0x03
	CTRLD = 0x04
)

type Shell struct {
	builtins []string
}

func NewShell() *Shell {
	return &Shell{builtins: []string{"exit", "echo", "type", "pwd", "cd"}}
}

func (shell *Shell) findExecutable(cmd string) string {
	paths := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
	for _, dir := range paths {
		// get all the files in a directory
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
			// log.Fatal(err)
		}
		for _, file := range files {
			// skip if directory
			// skip entry if names don't match
			if file.IsDir() {
				continue
			}
			filename := file.Name()
			if filename != cmd {
				continue
			}
			// get the file info
			info, err := file.Info()
			if err != nil {
				fmt.Printf("err getting info for %s: %s", filename, err)
			}
			// get the permission of file, i.e. info.Mode().Perm()
			// check if read write execute
			mode := info.Mode().Perm()
			// rwx - x is 0th bit
			// checking for owner-group-other
			// 100 || 010 || 001 -> 111
			if mode&0111 != 0 {
				fullPath := filepath.Join(dir, filename)
				return fullPath
			}
		}
	}
	return ""

}

func (shell *Shell) redirection(args []string) {
	var out_file *os.File
	n := len(args)
	var err error
	if len(args) < 2 {
		return
	}
	token := args[n-2]
	switch token {
	case "1>", ">":
		out_file, err = os.Create(args[n-1])
		os.Stdout = out_file
	case "2>":
		out_file, err = os.Create(args[n-1])
		os.Stderr = out_file
	case "1>>", ">>":
		out_file, err = os.OpenFile(args[n-1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		os.Stdout = out_file
	case "2>>":
		out_file, err = os.OpenFile(args[n-1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		os.Stderr = out_file
	}
	if err != nil {
		log.Printf("error: %v", err)
	}
}

func (shell *Shell) runExecutable(filepath string, args []string) {
	command := exec.Command(filepath, args...)
	var stdoutBuf, stderrBuf bytes.Buffer
	command.Stderr = &stderrBuf
	command.Stdout = &stdoutBuf
	err := command.Run()
	fmt.Fprintf(os.Stdout, "%s", stdoutBuf.String())
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s", stderrBuf.String())
	}
}

func (shell *Shell) handleType(args []string) {
	is_builtin := false
	for i := range shell.builtins {
		if shell.builtins[i] == args[0] {
			is_builtin = true
			break
		}
	}

	if is_builtin {
		fmt.Printf("%s is a shell builtin\n", args[0])
		return
	}
	cmd := args[0]
	filePath := shell.findExecutable(cmd)
	if filePath != "" {
		fmt.Printf("%s is %s\n", cmd, filePath)
		return
	}
	fmt.Printf("%s: not found\n", cmd)
}

func (shell *Shell) handlePwd() {
	wd, err := os.Getwd()
	if err != nil {
		log.Printf("error: %v", err)
	}
	fmt.Println(wd)
}

func (shell *Shell) handleCd(path string) {
	homepath := os.Getenv("HOME")
	if path[0] == '~' {
		if len(path) == 1 {
			path = homepath
		} else {
			path = filepath.Join(os.Getenv("HOME"), path[1:])
		}

	}
	err := os.Chdir(path)
	if err != nil {
		fmt.Printf("cd: %s: No such file or directory\n", path)
	}
}

func argParser(arg_string string) []string {
	n := len(arg_string)
	i := 0
	inside_single_quote := false
	inside_double_quote := false
	var results []string
	b := ""
	for i < n {
		ch := arg_string[i]
		// if we are outside the quotes
		if ch == '\\' && (!inside_double_quote && !inside_single_quote) {
			b = b + string(arg_string[i+1])
			i = i + 2
			continue
		}
		if ch == '\\' && inside_double_quote {
			if arg_string[i+1] == '"' || arg_string[i+1] == '\\' {
				b = b + string(arg_string[i+1])
				i = i + 2
				continue
			}
		}

		if ch != '"' && ch != '\'' && ch != ' ' {
			b = b + string(ch)
			i = i + 1
			continue
		}
		if ch == '\'' && !inside_double_quote {
			inside_single_quote = !inside_single_quote
			i = i + 1
			continue
		}
		if ch == '"' && !inside_single_quote {
			inside_double_quote = !inside_double_quote
			i = i + 1
			continue
		}
		// now we have a space
		if inside_single_quote || inside_double_quote {
			b = b + string(ch)
			i = i + 1
		} else {
			for (i < n) && (ch == ' ') {
				i = i + 1
				ch = arg_string[i]
			}
			results = append(results, b)
			b = ""
		}
	}
	if b != " " {
		results = append(results, b)
	}
	return results
}

func readline() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	var buf []byte
	redraw := func() {
		fmt.Print("\r$ ")
		fmt.Print(string(buf))
	}
	redraw()
	for {
		b, err := reader.ReadByte()
		if err != nil {
			return "", err
		}
		switch b {
		case '\r', '\n':
			fmt.Print("\r\n")
			return string(buf), nil
		case 0x04:
			return "", nil
		case '\t':
			// find matches for the current buffer
		case 127, 8:
			buf = buf[:len(buf)-1]
			redraw()
		default:
			buf = append(buf, b)
			redraw()
		}
	}
}

func main() {
	file, err := os.OpenFile(
		"app.log",
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0644,
	)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	log.SetOutput(file)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	shell := NewShell()
	for {

		fd := int(os.Stdin.Fd())

		// Save old state
		oldState, err := term.MakeRaw(fd)
		if err != nil {
			panic(err)
		}
		defer term.Restore(fd, oldState)

		line, err := readline()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}
		line = strings.TrimSpace(line)
		var args []string
		args = argParser(line)
		log.Println("line: ", line, "args: ", args)
		cmd := args[0]

		origStdout := os.Stdout
		origStderr := os.Stderr
		shell.redirection(args)

		if os.Stdout != origStdout || os.Stderr != origStderr {
			args = args[:len(args)-2]
		}

		if cmd == "exit" {
			os.Exit(0)
		} else if cmd == "echo" {
			fmt.Println(strings.Join(args[1:], " "))
		} else if cmd == "type" {
			shell.handleType(args[1:])
		} else if cmd == "pwd" {
			shell.handlePwd()
		} else if cmd == "cd" {
			shell.handleCd(args[1])
		} else {
			filepath := shell.findExecutable(cmd)
			if filepath == "" {
				fmt.Println(cmd + ": command not found")
			} else {
				shell.runExecutable(cmd, args[1:])
			}
		}
		os.Stdout = origStdout
		os.Stderr = origStderr
	}
}
