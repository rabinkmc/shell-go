package main

import (
	"reflect"
	"testing"
)

func TestSingleQuote(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{
			name: "single quote",
			in:   "echo 'hello from' the",
			want: []string{"echo", "hello from", "the"},
		},
		{
			name: "adjacent single quote",
			in:   "'hello''world'",
			want: []string{"helloworld"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := argParser(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("argParser(%q) = %v; want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestDoubleQuote(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{
			name: "double quote",
			in:   `echo "hello from"    the`,
			want: []string{"echo", "hello from", "the"},
		},
		{
			name: "adjacent double quote",
			in:   `"hello""world"`,
			want: []string{"helloworld"},
		},
		{
			name: "single quote inside double quote",
			in:   `"hello from Sam's" hurrah`,
			want: []string{"hello from Sam's", "hurrah"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := argParser(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("argParser(%q) = %v; want %v", tt.in, got, tt.want)
			}
		})
	}
}

// TestBackSlachOutsideQuotes
func TestBack(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{
			name: "case1",
			in:   `echo world\ \ \ \ \ \ script`,
			want: []string{"echo", "world      script"},
		},
		{
			name: "case2",
			in:   `before\ after`,
			want: []string{"before after"},
		},
		{
			name: "case3",
			in:   `test\nexample`,
			want: []string{"testnexample"},
		},
		{
			name: "case4",
			in:   `hello\\world`,
			want: []string{`hello\world`},
		},
		{
			name: "case5",
			in:   `\'hello\'`,
			want: []string{"'hello'"},
		},
		{
			name: "case6",
			in:   `echo "A \\ escapes itself"`,
			want: []string{"echo", `A \ escapes itself`},
		},
		{
			name: "case7",
			in:   `echo "A \" inside double quotes`,
			want: []string{"echo", `A " inside double quotes`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := argParser(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("argParser(%q) = %v; want %v", tt.in, got, tt.want)
			}
		})
	}

}
