package main

import (
	"math/rand"
	"runtime"
	"testing"
)

const benchTicks = 1000

func newBenchGame(threads int) *Game {
	rand.Seed(67)
	g := &Game{}
	option := MapOption{
		mapName:     "uk_map.png",
		maskName:    "uk_mask.png",
		densityName: "uk_density_mask.png",
	}
	StartGame(g, option, threads)
	return g
}

func runSim(b *testing.B, threads int) {
	// Let the Go runtime use as many OS threads as the sim is allowed to.
	prev := runtime.GOMAXPROCS(threads)
	defer runtime.GOMAXPROCS(prev)

	for b.Loop() {
		b.StopTimer()
		g := newBenchGame(threads)
		b.StartTimer()

		for i := 0; i < benchTicks && !g.eradicated; i++ {
			GameIter(g)
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*benchTicks)/1000, "µs/tick")
}

func BenchmarkSingleThreaded(b *testing.B) {
	runSim(b, 1)
}

func BenchmarkMultiThreaded(b *testing.B) {
	runSim(b, runtime.NumCPU())
}
