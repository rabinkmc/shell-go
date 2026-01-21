package main

import (
	"bufio"
	"fmt"
	"golang.org/x/term"
	"io"
	"log"
	"os"
	"strings"
)

type ReadLine struct {
	Buffer          []byte
	Cursor          int
	Completer       *Trie
	TabPending      bool
	CompletionLines int
}

func NewReadLine(completer *Trie) *ReadLine {
	return &ReadLine{Completer: completer}
}

func getTerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return 80 // default fallback
	}
	return width
}

func (rl *ReadLine) Redraw() {
	fmt.Print("\r\x1b[K$ ")
	fmt.Print(string(rl.Buffer))
	back := len(rl.Buffer) - rl.Cursor
	if back > 0 {
		fmt.Printf("\x1b[%dD", back)
	}
}

func (rl *ReadLine) ClearScreen() {
	// Clear entire screen and move cursor to top-left
	fmt.Print("\x1b[2J\x1b[H")

	// Redraw prompt + buffer
	rl.Redraw()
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

func (rl *ReadLine) show_completions(options []string) {
	fmt.Print("\x1b7") // save cursor position
	fmt.Print("\r\n")
	chars := strings.Join(options, "  ")
	fmt.Print(chars)
	fmt.Print("\r\n")
	width := getTerminalWidth()
	rl.CompletionLines = (len(chars) + width - 1) / width
	fmt.Print("\x1b8") // restore cursor position
}

func (rl *ReadLine) clearCompletions() {
	if rl.CompletionLines == 0 {
		return
	}
	// move down to the line with options
	fmt.Print("\x1b[1B") // move cursor down 1 line
	for i := 0; i < rl.CompletionLines; i++ {
		fmt.Print("\r\x1b[K") // clear that line
		fmt.Print("\x1b[1A")  // move cursor back up
	}
	fmt.Print("\r\x1b[K")
	fmt.Printf("\r\x1b[%dC", rl.Cursor)
	rl.CompletionLines = 0
}

func (rl *ReadLine) append_cword(end int, s string) {
	after := string(rl.Buffer[end:])
	rl.Buffer = append(rl.Buffer[:end], s...)
	rl.Buffer = append(rl.Buffer, after...)
	rl.Cursor = end + len(s)
	log.Println("cursor at:", rl.Cursor)
}

func (rl *ReadLine) readline() (string, error) {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		panic(err)
	}
	defer term.Restore(fd, oldState)

	reader := bufio.NewReader(os.Stdin)
	rl.Redraw()
	for {
		b, err := reader.ReadByte()
		if err != nil {
			return "", err
		}
		if b != '\t' {
			rl.clearCompletions()
			rl.TabPending = false
		}
		switch b {

		case 0x0c: // Ctrl+L
			rl.ClearScreen()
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

			prefix_root := rl.Completer.PrefixRoot(string(prefix))
			desc := []string{}
			if prefix_root != nil {
				desc = prefix_root.Descendants()
			}
			options := []string{}
			for _, suffix := range desc {
				options = append(options, prefix+suffix)
			}
			log.Println("cword", prefix, "options", options)
			switch len(options) {
			case 0:
				fmt.Print("\a")
			case 1:
				rl.append_cword(end, desc[0])
				rl.Redraw()
			default:
				if rl.TabPending {
					rl.show_completions(options)
					rl.TabPending = false
				} else {
					rl.TabPending = true
					fmt.Print("\a")
					rl.Redraw()
				}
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
