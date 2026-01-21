package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

type ReadLine struct {
	Buffer    []byte
	Cursor    int
	Completer *Trie
}

func NewReadLine(completer *Trie) *ReadLine {
	return &ReadLine{Completer: completer}
}

func (rl *ReadLine) Redraw() {
	fmt.Print("\r\x1b[K$ ")
	fmt.Print(string(rl.Buffer))
	back := len(rl.Buffer) - rl.Cursor
	if back > 0 {
		fmt.Printf("\x1b[%dD", back)
	}
}

func (rl *ReadLine) Clear() {
	rl.Buffer = []byte{}
	rl.Cursor = 0
}

func (rl *ReadLine) Left() {
	// clamp at beginning
	if rl.Cursor <= 0 {
		return
	}
	rl.Cursor--
	rl.Redraw()
	log.Println("cursor at:", rl.Cursor)
}

func (rl *ReadLine) Right() {
	// max_size is the buffer size
	// clamp at the end
	if rl.Cursor >= len(rl.Buffer) {
		return
	}
	rl.Cursor++
	rl.Redraw()
	log.Println("cursor at:", rl.Cursor)
}

func (rl *ReadLine) Pop() {
	if rl.Cursor == 0 {
		return
	}
	i := rl.Cursor - 1
	rl.Buffer = append(rl.Buffer[:i], rl.Buffer[i+1:]...)
	rl.Cursor--
	rl.Redraw()
	log.Println("cursor at:", rl.Cursor)
}

func (rl *ReadLine) Insert(b byte) {
	i := rl.Cursor

	rl.Buffer = append(rl.Buffer, 0)     // grow slice by 1
	copy(rl.Buffer[i+1:], rl.Buffer[i:]) // shift right
	rl.Buffer[i] = b

	rl.Cursor++
	rl.Redraw()
	log.Println("cursor at:", rl.Cursor)
}

func (rl *ReadLine) currentWord() (start, end int) {
	end = rl.Cursor
	start = end

	isWordChar := func(b byte) bool {
		return !(b == ' ' || b == '\t')
	}

	for start > 0 && isWordChar(rl.Buffer[start-1]) {
		start--
	}
	return start, end
}

func (rl *ReadLine) append_cword(start int, end int, s string) {
	log.Println("start:", start, "end:", end, rl.Buffer)
	after := string(rl.Buffer[end:])
	rl.Buffer = append(rl.Buffer[:end], s...)
	rl.Buffer = append(rl.Buffer, after...)
	rl.Cursor = end + len(s)
	log.Println("cursor at:", rl.Cursor)
}

func (rl *ReadLine) readline() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	rl.Redraw()
	for {
		b, err := reader.ReadByte()
		if err != nil {
			return "", err
		}
		switch b {
		case '\x1b':
			// handle escape sequences
			b1, err := reader.ReadByte()
			if err != nil {
				return "", err
			}
			if b1 == '[' {
				b2, err := reader.ReadByte()
				if err != nil {
					return "", err
				}
				switch b2 {
				case 'A':
				case 'B':
				case 'C':
					// right arrow
					rl.Right()
				case 'D':
					rl.Left()
					// left arrow
				}
			}

		case '\r', '\n':
			fmt.Print("\r\n")
			return string(rl.Buffer), nil
		case 0x04:
			fmt.Print("\r\n")
			return "", io.EOF
		case 0x15:
			rl.Clear()
			rl.Redraw()
		case '\t':
			// find matches for the current buffer
			start, end := rl.currentWord()
			prefix := string(rl.Buffer[start:end])
			prefix_root := rl.Completer.PrefixRoot(
				string(rl.Buffer),
			)
			desc := []string{}
			if prefix_root != nil {
				desc = prefix_root.Descendants()
			}
			options := []string{}
			for _, suffix := range desc {
				options = append(options, prefix+suffix)
			}
			log.Println(options)
			switch len(options) {
			case 0:
				fmt.Print("\a")
			case 1:
				rl.Buffer = []byte(desc[0])
				rl.append_cword(start, end, prefix)
				rl.Redraw()
			}

		case 127, 8:
			// backspace
			rl.Pop()
		default:
			// this is where we insert the character
			rl.Insert(b)
		}
	}
}
