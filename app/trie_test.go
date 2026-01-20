package main

import (
	"fmt"
	"testing"
)

func TestTrie(t *testing.T) {
	root := NewTrie()
	words := []string{"rabin", "rakesh", "rajan"}
	for _, word := range words {
		root.Insert(word)
	}
	if !root.Search("rabin") {
		t.Fatalf("Failed in word search")
	}
	fmt.Println(root.PrefixRoot("ra").Descendants())
}
