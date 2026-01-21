package main

import "sort"

type Trie struct {
	Children map[byte]*Trie
	is_word  bool
}

func NewTrie() *Trie {
	return &Trie{
		Children: make(map[byte]*Trie),
	}
}

func (root *Trie) Insert(word string) {
	curr := root
	for i := range word {
		b := word[i]
		_, exists := curr.Children[b]
		if !exists {
			curr.Children[b] = NewTrie()
		}
		curr = curr.Children[b]
	}
	curr.is_word = true
}

func (root *Trie) Search(word string) bool {
	curr := root
	for i := range word {
		b := word[i]
		_, exists := curr.Children[b]
		if !exists {
			return false
		}
		curr = curr.Children[b]
	}
	return curr.is_word == true
}

func (root *Trie) PrefixRoot(prefix string) *Trie {
	curr := root
	for i := range prefix {
		b := prefix[i]
		_, exists := curr.Children[b]
		if !exists {
			return nil
		}
		curr = curr.Children[b]
	}
	return curr
}

func (root *Trie) Descendants() []string {
	curr := []byte{}
	res := []string{}
	var dfs func(*Trie)
	dfs = func(node *Trie) {
		if node.is_word {
			res = append(res, string(curr))
		}
		for b, adj := range node.Children {
			curr = append(curr, b)
			dfs(adj)
			curr = curr[:len(curr)-1]
		}
	}
	dfs(root)
	sort.Strings(res)
	return res
}
