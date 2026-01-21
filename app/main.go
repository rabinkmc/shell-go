package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func log_to_file() {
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

}

func main() {
	log_to_file()

	shell := NewShell()
	for {
		line, err := NewReadLine(shell.completer).readline()
		if err == io.EOF {
			log.Println("eof encountered exiting")
			break
		}
		if err != nil {
			log.Fatalf("error encountered: %v\n", err)
		}
		line = strings.TrimSpace(line)
		var args []string
		args = argParser(line)
		cmd := args[0]

		args, redir, err := shell.redirection(args)
		log.Println(args)
		if err != nil {
			log.Fatalf("err in redirection: %v", err)
		}

		if cmd == "exit" {
			log.Println("exiting shell")
			break
		} else if cmd == "echo" {
			shell.HandleEcho(args[1:], redir.stdout)
		} else if cmd == "type" {
			shell.HandleType(args[1:], redir.stdout, redir.stderr)
		} else if cmd == "pwd" {
			shell.HandlePwd(redir.stdout)
		} else if cmd == "cd" {
			shell.HandleCd(args[1], redir.stderr)
		} else {
			executable := shell.findExecutable(cmd)
			if executable == nil {
				fmt.Fprintln(redir.stdout, cmd+": command not found")
			} else {
				shell.runExecutable(
					cmd,
					args[1:],
					redir.stdout,
					redir.stderr,
				)
			}
		}
	}
}
