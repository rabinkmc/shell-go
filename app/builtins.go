package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func (shell *Shell) HandleEcho(args []string, stdout io.Writer) {
	fmt.Fprintln(stdout, strings.Join(args, " "))
}

func (shell *Shell) HandleType(
	args []string,
	stdout,
	stderr io.Writer,
) {
	is_builtin := false
	for i := range shell.builtins {
		if shell.builtins[i] == args[0] {
			is_builtin = true
			break
		}
	}

	if is_builtin {
		fmt.Fprintf(stdout, "%s is a shell builtin\n", args[0])
		return
	}
	cmd := args[0]
	executable := shell.findExecutable(cmd)
	if executable != nil {
		fmt.Fprintf(stdout, "%s is %s\n", cmd, executable.Path)
		return
	} else {
		fmt.Fprintf(stderr, "%s: not found\n", cmd)
	}
}

func (shell *Shell) HandlePwd(stdout io.Writer) {
	wd, err := os.Getwd()
	if err != nil {
		log.Printf("error: %v", err)
	}
	fmt.Fprintln(stdout, wd)
}

func (shell *Shell) HandleCd(path string, stderr io.Writer) {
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
		fmt.Fprintf(stderr, "cd: %s: No such file or directory\n", path)
	}
}
