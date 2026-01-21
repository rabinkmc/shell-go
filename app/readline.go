package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

type ReadLine struct {
	Buffer []byte
	Cursor uint16
}

func NewReadLine() *ReadLine {
	return &ReadLine{}
}

func (rl *ReadLine) Redraw() {
	fmt.Print("\r\x1b[K$ ")
	fmt.Print(string(rl.Buffer))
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
	log.Println("cursor at: %d", rl.Cursor)
}

func (rl *ReadLine) Right() {
	// max_size is the buffer size
	// clamp at the end
	if rl.Cursor >= uint16(len(rl.Buffer)) {
		return
	}
	rl.Cursor++
	log.Println("cursor at: %d", rl.Cursor)
}

func (rl *ReadLine) Pop() {
	if len(rl.Buffer) == 0 {
		return
	}
	rl.Buffer = rl.Buffer[:len(rl.Buffer)-1]
	rl.Cursor--
}

func (rl *ReadLine) Insert(b byte) {
	after := string(rl.Buffer[rl.Cursor:])
	rl.Buffer = append(rl.Buffer[:rl.Cursor], b)
	rl.Buffer = append(rl.Buffer, []byte(after)...)
	rl.Cursor++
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
					rl.Left()
				case 'D':
					rl.Right()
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
			log.Println("here in tab")
		case 127, 8:
			// backspace
			rl.Pop()
			rl.Redraw()
		default:
			// this is where we insert the character
			rl.Insert(b)
			rl.Redraw()
		}
	}
}
