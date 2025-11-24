package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	shell_builtins := []string{"exit", "echo", "type"}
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
			found := false
			for i := range shell_builtins {
				if shell_builtins[i] == args[1] {
					found = true
					break
				}
			}
			if found {
				fmt.Printf("%s is a shell builtin\n", args[1])
			} else {
				fmt.Println("invalid command: not found")
			}
		} else {
			fmt.Println(args_str + ": command not found")
		}

	}
}
