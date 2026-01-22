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

func get_common_prefix(a, b string) string {
	n1 := len(a)
	n2 := len(b)
	n := min(n1, n2)
	var buf strings.Builder
	for i := 0; i < n; i++ {
		if a[i] == b[i] {
			buf.WriteByte(a[i])
		} else {
			return buf.String()
		}
	}
	return buf.String()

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
	fmt.Print("\x1b[2J\x1b[H")
	rl.Redraw()
}

func (rl *ReadLine) Clear() {
	rl.Buffer = []byte{}
	rl.Cursor = 0
}

func (rl *ReadLine) Left() {
	if rl.Cursor <= 0 {
		return
	}
	rl.Cursor--
	rl.Redraw()
}

func (rl *ReadLine) Right() {
	if rl.Cursor >= len(rl.Buffer) {
		return
	}
	rl.Cursor++
	rl.Redraw()
}

func (rl *ReadLine) Pop() {
	if rl.Cursor == 0 {
		return
	}
	i := rl.Cursor - 1
	rl.Buffer = append(rl.Buffer[:i], rl.Buffer[i+1:]...)
	rl.Cursor--
	rl.Redraw()
}

func (rl *ReadLine) Insert(b byte) {
	i := rl.Cursor
	rl.Buffer = append(rl.Buffer, 0)
	copy(rl.Buffer[i+1:], rl.Buffer[i:])
	rl.Buffer[i] = b
	rl.Cursor++
	rl.Redraw()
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
	// fmt.Print("\x1b7") // save cursor position
	fmt.Print("\r\n")
	chars := strings.Join(options, "  ")
	fmt.Print(chars)
	fmt.Print("\r\n")
	width := getTerminalWidth()
	rl.CompletionLines = (len(chars) + width - 1) / width
	// fmt.Print("\x1b8") // restore cursor position
	rl.Redraw()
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

func (rl *ReadLine) replace_cword(start int, end int, s string) {
	after := string(rl.Buffer[end:])
	rl.Buffer = append(rl.Buffer[:start], s...)
	rl.Buffer = append(rl.Buffer, after...)
	rl.Cursor = start + len(s)
}

func (rl *ReadLine) handleTab() {
	start, end := rl.currentWord()
	prefix := string(rl.Buffer[start:end])

	prefix_root := rl.Completer.PrefixRoot(string(prefix))
	desc := []string{}
	if prefix_root != nil {
		desc = prefix_root.Descendants()
	}
	options := []string{}
	lcp := ""
	for _, suffix := range desc {
		option := prefix + suffix
		options = append(options, option)
		if lcp == "" {
			lcp = option
		} else {
			lcp = get_common_prefix(lcp, option)
		}
	}
	log.Println("cword", prefix, "options", options)
	switch len(options) {
	case 0:
		fmt.Print("\a")
	case 1:
		rl.replace_cword(start, end, options[0]+" ")
		rl.Redraw()
	default:
		if rl.TabPending {
			rl.show_completions(options)
			rl.TabPending = false
		} else {
			rl.TabPending = true
			fmt.Print("\a")
			rl.replace_cword(start, end, lcp)
			rl.Redraw()
		}
	}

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
					rl.Right()
				case 'D':
					rl.Left()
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
			rl.handleTab()
		case 127, 8:
			rl.Pop()
		default:
			rl.Insert(b)
		}
	}
}
