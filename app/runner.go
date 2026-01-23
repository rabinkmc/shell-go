package main

import (
	"context"
	"io"
	"os/exec"
	"sync"
)

type Runner interface {
	Run(ctx context.Context, cmd *Command) error
}

type BuiltinRunner struct {
	shell *Shell
}

type ExecUnit struct {
	cmd    *Command
	runner Runner
}

func (b *BuiltinRunner) Run(ctx context.Context, cmd *Command) error {
	name := cmd.args[0]
	fn, exists := b.shell.builtins[name]
	if !exists {
		return nil
	}
	return fn(ctx, cmd)
}

type ExecRunner struct {
	executable *Executable
}

func (e *ExecRunner) Run(ctx context.Context, cmd *Command) error {
	c := exec.CommandContext(ctx, e.executable.Name, cmd.args[1:]...)
	c.Stdin = cmd.stdin
	c.Stdout = cmd.stdout
	c.Stderr = cmd.stderr
	err := c.Run()
	return err
}

func executePipeline(execUnits []*ExecUnit) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(execUnits))

	for _, eu := range execUnits {
		switch eu.runner.(type) {
		case *BuiltinRunner:
			err := eu.runner.Run(context.Background(), eu.cmd)
			if err != nil {
				return err
			}
			if w, ok := eu.cmd.stdout.(*io.PipeWriter); ok {
				w.Close()
			}

		case *ExecRunner:
			wg.Add(1)
			go func(r Runner, c *Command) {
				defer wg.Done()
				err := r.Run(context.Background(), c)
				if err != nil {
					errChan <- err
				}
				if w, ok := c.stdout.(*io.PipeWriter); ok {
					w.Close()
				}
			}(eu.runner, eu.cmd)
		}
	}

	wg.Wait()
	close(errChan)
	for err := range errChan {
		if err != nil {
			return err
		}
	}
	return nil
}
