package cgo

/*
#cgo CFLAGS: -I../../c/trie
#cgo LDFLAGS: -L../../c/trie -ltrie
#include <stdlib.h>
#include "trie.h"
*/
import "C"
import "unsafe"

type Trie struct {
	root *C.TrieNode
}

func NewTrie() *Trie {
	return &Trie{
		root: C.createNode(),
	}
}

func (t *Trie) Insert(word string) {
	cstr := C.CString(word)
	defer C.free(unsafe.Pointer(cstr))
	C.insert(t.root, cstr)
}

func (t *Trie) Search(word string) bool {
	cstr := C.CString(word)
	defer C.free(unsafe.Pointer(cstr))
	return bool(C.search(t.root, cstr))
}

func (t *Trie) StartsWith(prefix string) bool {
	cstr := C.CString(prefix)
	defer C.free(unsafe.Pointer(cstr))
	return bool(C.startsWith(t.root, cstr))
}

func (t *Trie) Delete(word string) {
	cstr := C.CString(word)
	defer C.free(unsafe.Pointer(cstr))
	C.deleteWord(t.root, cstr, 0)
}
