package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Executable struct {
	Name string
	Path string
	Mode fs.FileMode
}

type ExecIndex struct {
	byName map[string][]Executable
}

func buildExecIndex(completer *Trie) *ExecIndex {
	idx := &ExecIndex{
		byName: make(map[string][]Executable),
	}

	paths := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
	// path->dir->files->check-perm

	for _, dir := range paths {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			info, err := entry.Info()
			if err != nil {
				continue
			}

			// executable bit check
			if info.Mode().Perm()&0111 == 0 {
				continue
			}

			name := entry.Name()
			fullPath := filepath.Join(dir, name)

			idx.byName[name] = append(idx.byName[name], Executable{
				Name: name,
				Path: fullPath,
				Mode: info.Mode(),
			})
			completer.Insert(name)
		}
	}
	return idx
}

func (idx *ExecIndex) Find(cmd string) *Executable {
	execs, ok := idx.byName[cmd]
	if !ok || len(execs) == 0 {
		return nil
	}
	return &execs[0]
}
