package main

import (
	"fmt"
	"io"
	"os"
)

type IO struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

type Shell struct {
	builtins           map[string]BuiltinFunc
	execIndex          *ExecIndex
	completer          *Trie
	history            []string
	historyAppendIndex map[string]int
}

type Command struct {
	args   []string
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

func NewShell() (*Shell, error) {
	shell := &Shell{}
	shell.completer = NewTrie()
	// builtins
	shell.builtins = make(map[string]BuiltinFunc)
	shell.builtins["echo"] = shell.handleEcho
	shell.builtins["pwd"] = shell.handlePwd
	shell.builtins["type"] = shell.handleType
	shell.builtins["cd"] = shell.handleCd
	shell.builtins["exit"] = shell.handleExit
	shell.builtins["history"] = shell.handleHistory
	shell.history = []string{}
	// add to prefix tree
	for builtin := range shell.builtins {
		shell.completer.Insert(builtin)
	}
	// build prefix tree from executable paths
	shell.execIndex = buildExecIndex(shell.completer)
	shell.historyAppendIndex = make(map[string]int)
	hist_file := os.Getenv("HISTFILE")
	if hist_file != "" {
		history, err := readHistory(hist_file)
		if err != nil {
			return nil, err
		}
		shell.history = append(shell.history, history...)
	}
	return shell, nil
}

func (shell *Shell) findExecutable(cmd string) *Executable {
	return shell.execIndex.Find(cmd)
}

func redirection(args []string) ([]string, IO, error) {
	io := IO{
		stdout: os.Stdout,
		stderr: os.Stderr,
		stdin:  os.Stdin,
	}
	n := len(args)
	if n < 2 {
		return args, io, nil
	}
	switch args[n-2] {
	case "1>", ">":
		f, err := os.Create(args[n-1])
		if err != nil {
			return nil, io, err
		}
		io.stdout = f
		return args[:n-2], io, nil
	case "2>":
		f, err := os.Create(args[n-1])
		if err != nil {
			return nil, io, err
		}
		io.stderr = f
		return args[:n-2], io, nil
	case "1>>", ">>":
		f, err := os.OpenFile(args[n-1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, io, err
		}
		io.stdout = f
		return args[:n-2], io, nil
	case "2>>":
		f, err := os.OpenFile(args[n-1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, io, err
		}
		io.stderr = f
		return args[:n-2], io, nil
	}
	return args, io, nil
}

func parse(s string) []string {
	n := len(s)
	i := 0
	in_single := false
	in_double := false
	var results []string
	b := ""
	for i < n {
		ch := s[i]
		// if we are outside the quotes
		if ch == '\\' && (!in_double && !in_single) {
			b = b + string(s[i+1])
			i = i + 2
			continue
		}
		if ch == '\\' && in_double {
			if s[i+1] == '"' || s[i+1] == '\\' {
				b = b + string(s[i+1])
				i = i + 2
				continue
			}
		}

		if ch != '"' && ch != '\'' && ch != ' ' {
			b = b + string(ch)
			i = i + 1
			continue
		}
		if ch == '\'' && !in_double {
			in_single = !in_single
			i = i + 1
			continue
		}
		if ch == '"' && !in_single {
			in_double = !in_double
			i = i + 1
			continue
		}
		// now we have a space
		if in_single || in_double {
			b = b + string(ch)
			i = i + 1
		} else {
			for (i < n) && (ch == ' ') {
				i = i + 1
				ch = s[i]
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

func splitOnPipe(args []string) [][]string {
	res := [][]string{}
	n := len(args)
	curr := []string{}
	for i := 0; i < n; i++ {
		if args[i] == "|" {
			res = append(res, curr)
			curr = []string{}
		} else {
			curr = append(curr, args[i])
		}
	}
	res = append(res, curr)
	return res
}

func getCmds(args [][]string) ([]*Command, error) {
	cmds := []*Command{}
	for _, segment := range args {
		params, io, err := redirection(segment)
		if err != nil {
			return nil, err
		}
		cmd := &Command{
			args:   params,
			stdout: io.stdout,
			stderr: io.stderr,
			stdin:  io.stdin,
		}
		cmds = append(cmds, cmd)
	}
	return cmds, nil
}

func wirePipes(cmds []*Command) {
	n := len(cmds)
	if n < 2 {
		return
	}
	for i := 0; i < n-1; i++ {
		r, w := io.Pipe()
		cmds[i].stdout = w
		cmds[i+1].stdin = r
	}
}

func (s *Shell) isBuiltin(cmd string) bool {
	_, exists := s.builtins[cmd]
	return exists
}

func (s *Shell) Resolve(cmds []*Command) ([]*ExecUnit, error) {
	runners := []Runner{}
	execUnits := []*ExecUnit{}
	for _, cmd := range cmds {
		args := cmd.args
		if len(args) == 0 {
			return nil, nil
		}

		name := args[0]
		if s.isBuiltin(name) {
			runner := &BuiltinRunner{shell: s}
			runners = append(runners, runner)
			execUnits = append(execUnits, &ExecUnit{cmd, runner})
		} else {
			executable := s.execIndex.Find(name)
			if executable == nil {
				return nil, fmt.Errorf("%s: command not found", name)
			}
			runner := &ExecRunner{executable: executable}
			runners = append(runners, runner)
			execUnits = append(execUnits, &ExecUnit{cmd, runner})
		}
	}
	return execUnits, nil
}
