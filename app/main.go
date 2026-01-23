package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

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
		line, err := NewReadLine(shell.completer).readline()
		if err == ExitErrorShell {
			log.Println("eof encountered exiting")
			break
		}
		if err != nil {
			log.Fatalf("error encountered: %v\n", err)
		}

		args := parse(strings.TrimSpace(line))
		cmds, err := getCmds(splitOnPipe(args))
		if err != nil {
			log.Fatalf("err in pipe creation: %v", err)
		}
		execUnits, err := shell.Resolve(cmds)
		if err != nil {
			log.Printf("%v\n", err)
			fmt.Fprintf(os.Stderr, "%v\n", err)
			continue
		}
		wirePipes(cmds)
		// for _, cmd := range cmds {
		// 	log.Printf("%#v\n", cmd.args)
		// }
		err = executePipeline(execUnits)
		if err == ExitErrorShell {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
		}
	}
}
