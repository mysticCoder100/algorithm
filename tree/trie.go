package tree

import "fmt"

type TrieNode struct {
	children map[byte]*TrieNode
}

func newTrieNode() *TrieNode {
	return &TrieNode{
		children: make(map[byte]*TrieNode),
	}
}

func (t *TrieNode) insert(data []byte) {
	curr := t
	for _, i := range data {
		if _, ok := curr.children[i]; !ok {
			curr.children[i] = newTrieNode()
		}
		curr = curr.children[i]
	}
	curr.children['*'] = newTrieNode()
}

type Trie struct {
	root *TrieNode
}

func NewTrie() *Trie {
	return &Trie{root: newTrieNode()}
}

func Run() {
	trie := *NewTrie()

	data := [][]byte{[]byte("ace"), []byte("bad"), []byte("cat")}

	for _, d := range data {
		trie.root.insert(d)
	}

	fmt.Println(trie.root)
	trie.root.insert([]byte("act"))
	fmt.Println(trie.root.children['a'].children['c'])
}
