package main

import (
	"io"
	"os"
	"os/exec"
)

type Shell struct {
	builtins   []string
	exec_index *ExecIndex
	completer  *Trie
}

type Redirection struct {
	stdout io.Writer
	stderr io.Writer
}

func NewShell() *Shell {
	completer := NewTrie()
	builtins := []string{"exit", "echo", "type", "pwd", "cd"}
	for _, builtin := range builtins {
		completer.Insert(builtin)
	}
	exec_index := BuildExecIndex(completer)
	return &Shell{
		builtins:   builtins,
		exec_index: exec_index,
		completer:  completer,
	}
}

func (shell *Shell) findExecutable(cmd string) *Executable {
	return shell.exec_index.Find(cmd)
}

func (shell *Shell) redirection(args []string) ([]string, *Redirection, error) {
	redirection := &Redirection{
		stdout: os.Stdout,
		stderr: os.Stderr,
	}
	n := len(args)
	if n < 2 {
		return args, redirection, nil
	}
	switch args[n-2] {
	case "1>", ">":
		f, err := os.Create(args[n-1])
		if err != nil {
			return nil, redirection, err
		}
		redirection.stdout = f
		return args[:n-2], redirection, nil
	case "2>":
		f, err := os.Create(args[n-1])
		if err != nil {
			return nil, redirection, err
		}
		redirection.stderr = f
		return args[:n-2], redirection, nil
	case "1>>", ">>":
		f, err := os.OpenFile(args[n-1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, redirection, err
		}
		redirection.stdout = f
		return args[:n-2], redirection, nil
	case "2>>":
		f, err := os.OpenFile(args[n-1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, redirection, err
		}
		redirection.stderr = f
		return args[:n-2], redirection, nil
	}
	return args, redirection, nil
}

func (shell *Shell) runExecutable(
	filepath string,
	args []string,
	stdout,
	stderr io.Writer,
) error {
	cmd := exec.Command(filepath, args...)
	cmd.Stderr = stderr
	cmd.Stdout = stdout
	cmd.Stdin = os.Stdin
	return cmd.Run()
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
