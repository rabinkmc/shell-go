package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type Shell struct {
	builtins []string
}

func NewShell() *Shell {
	return &Shell{builtins: []string{"exit", "echo", "type"}}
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
	paths := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
	fmt.Println(paths)
	// iterate over directories
	for _, dir := range paths {
		// get all the files in a directory
		files, err := os.ReadDir(dir)
		if err != nil {
			log.Fatal(err)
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
				fmt.Printf("%s is %s\n", cmd, fullPath)
				return
			}
		}
	}
	fmt.Printf("%s: not found\n", cmd)
}

func main() {
	shell := NewShell()
	for {
		fmt.Fprint(os.Stdout, "$ ")
		args_str, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {

			fmt.Fprintln(os.Stderr, "Error reading input:", err)

			os.Exit(1)

		}
		args_str = strings.TrimSpace(args_str)
		var args []string
		args = strings.Split(args_str, " ")
		cmd := args[0]

		if cmd == "exit" {
			os.Exit(0)
		} else if cmd == "echo" {
			fmt.Println(strings.Join(args[1:], " "))
		} else if cmd == "type" {
			shell.handleType(args[1:])
		} else {
			fmt.Println(args_str + ": command not found")
		}

	}
}
