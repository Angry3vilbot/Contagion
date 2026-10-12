package main

import "testing"

func BenchmarkSimpleSingleThreaded(b *testing.B) {
	for b.Loop() {
		main()
	}
}
