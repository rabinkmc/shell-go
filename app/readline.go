package main

import (
	"bufio"
	"fmt"
	"golang.org/x/term"
	"log"
	"os"
	"strings"
)

type ReadLine struct {
	buffer          []byte
	cursor          int
	shell           *Shell
	tabPending      bool
	completionLines int
	hist_index      int
}

func commonPrefix(a, b string) string {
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

func NewReadLine(shell *Shell) *ReadLine {
	n := len(shell.history)
	return &ReadLine{shell: shell, hist_index: n}
}

func getTerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return 80 // default fallback
	}
	return width
}

func (rl *ReadLine) redraw() {
	fmt.Print("\r\x1b[K$ ")
	fmt.Print(string(rl.buffer))
	back := len(rl.buffer) - rl.cursor
	if back > 0 {
		fmt.Printf("\x1b[%dD", back)
	}
}

func (rl *ReadLine) clearScreen() {
	fmt.Print("\x1b[2J\x1b[H")
	rl.redraw()
}

func (rl *ReadLine) clear() {
	rl.buffer = []byte{}
	rl.cursor = 0
}

func (rl *ReadLine) left() {
	if rl.cursor <= 0 {
		return
	}
	rl.cursor--
	rl.redraw()
}

func (rl *ReadLine) right() {
	if rl.cursor >= len(rl.buffer) {
		return
	}
	rl.cursor++
	rl.redraw()
}

func (rl *ReadLine) up() {
	if len(rl.shell.history) == 0 {
		return
	}
	if rl.hist_index > 0 {
		rl.hist_index--
	}
	rl.buffer = []byte(rl.shell.history[rl.hist_index])
	rl.cursor = len(rl.buffer)
	rl.redraw()
}

func (rl *ReadLine) down() {
	if len(rl.shell.history) == 0 {
		return
	}
	if rl.hist_index < len(rl.shell.history)-1 {
		rl.hist_index++
	}
	rl.buffer = []byte(rl.shell.history[rl.hist_index])
	rl.cursor = len(rl.buffer)
	rl.redraw()
}

func (rl *ReadLine) pop() {
	if rl.cursor == 0 {
		return
	}
	i := rl.cursor - 1
	rl.buffer = append(rl.buffer[:i], rl.buffer[i+1:]...)
	rl.cursor--
	rl.redraw()
}

func (rl *ReadLine) insert(b byte) {
	i := rl.cursor
	rl.buffer = append(rl.buffer, 0)
	copy(rl.buffer[i+1:], rl.buffer[i:])
	rl.buffer[i] = b
	rl.cursor++
	rl.redraw()
}

func (rl *ReadLine) currentWord() (start, end int) {
	end = rl.cursor
	start = end
	isWordChar := func(b byte) bool {
		return !(b == ' ' || b == '\t')
	}
	for start > 0 && isWordChar(rl.buffer[start-1]) {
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
	rl.completionLines = (len(chars) + width - 1) / width
	// fmt.Print("\x1b8") // restore cursor position
	rl.redraw()
}

func (rl *ReadLine) clearCompletions() {
	if rl.completionLines == 0 {
		return
	}
	// move down to the line with options
	fmt.Print("\x1b[1B") // move cursor down 1 line
	for i := 0; i < rl.completionLines; i++ {
		fmt.Print("\r\x1b[K") // clear that line
		fmt.Print("\x1b[1A")  // move cursor back up
	}
	fmt.Print("\r\x1b[K")
	fmt.Printf("\r\x1b[%dC", rl.cursor)
	rl.completionLines = 0
}

func (rl *ReadLine) replace_cword(start int, end int, s string) {
	after := string(rl.buffer[end:])
	rl.buffer = append(rl.buffer[:start], s...)
	rl.buffer = append(rl.buffer, after...)
	rl.cursor = start + len(s)
}

func (rl *ReadLine) handleTab() {
	start, end := rl.currentWord()
	prefix := string(rl.buffer[start:end])

	prefix_root := rl.shell.completer.PrefixRoot(string(prefix))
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
			lcp = commonPrefix(lcp, option)
		}
	}
	log.Println("cword", prefix, "options", options)
	switch len(options) {
	case 0:
		fmt.Print("\a")
	case 1:
		rl.replace_cword(start, end, options[0]+" ")
		rl.redraw()
	default:
		if rl.tabPending {
			rl.show_completions(options)
			rl.tabPending = false
		} else {
			rl.tabPending = true
			fmt.Print("\a")
			rl.replace_cword(start, end, lcp)
			rl.redraw()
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
	rl.redraw()
	for {
		b, err := reader.ReadByte()
		if err != nil {
			return "", err
		}
		if b != '\t' {
			rl.clearCompletions()
			rl.tabPending = false
		}
		switch b {

		case 0x0c: // Ctrl+L
			rl.clearScreen()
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
					rl.up()
				case 'B':
					rl.down()
				case 'C':
					rl.right()
				case 'D':
					rl.left()
				}
			}

		case '\r', '\n':
			fmt.Print("\r\n")
			cmd := string(rl.buffer)
			rl.shell.history = append(rl.shell.history, cmd)
			return string(rl.buffer), nil
		case 0x04:
			fmt.Print("\r\n")
			return "", ExitErrorShell
		case 0x15:
			rl.clear()
			rl.redraw()
		case '\t':
			rl.handleTab()
		case 127, 8:
			rl.pop()
		default:
			rl.insert(b)
		}
	}
}
