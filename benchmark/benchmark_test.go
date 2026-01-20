package main

import (
	"ffi/wrapper/cgo"
	"fmt"
	"testing"
)

// func BenchmarkAddNumbersCGO(b *testing.B) {
// 	// b.ReportAllocs()
// 	for i := 0; i < b.N; i++ {
// 		cgo.AddNumbers(58, 60)
// 	}
// }

// func BenchmarkProcessStringCGO(b *testing.B) {
// 	// b.ReportAllocs()
// 	for i := 0; i < b.N; i++ {
// 		cgo.ProcessString("Test 123")
// 	}
// }

// func BenchmarkComputeIntensiveCGO(b *testing.B) {
// 	// b.ReportAllocs()
// 	for i := 0; i < b.N; i++ {
// 		cgo.ComputeIntensive(10)
// 	}
// }

// func BenchmarkProcessArrayCGO(b *testing.B) {
// 	// b.ReportAllocs()
// 	arr := make([]int, 1000)

// 	for i := 0; i < b.N; i++ {
// 		cgo.ProcessArray(arr)
// 	}
// }

func BenchmarkTrieInsert(b *testing.B) {
	words := make([]string, 10000)
	for i := 0; i < len(words); i++ {
		words[i] = fmt.Sprintf("word%d", i)
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		t := cgo.NewTrie()
		for _, w := range words {
			t.Insert(w)
		}
	}
}

func BenchmarkTrieSearch(b *testing.B) {
	t := cgo.NewTrie()

	for i := 0; i < 10000; i++ {
		t.Insert(fmt.Sprintf("word%d", i))
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		t.Search("word9999")
	}
}

func BenchmarkTrieStartsWith(b *testing.B) {
	t := cgo.NewTrie()

	for i := 0; i < 10000; i++ {
		t.Insert(fmt.Sprintf("apple%d", i))
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		t.StartsWith("app")
	}
}
