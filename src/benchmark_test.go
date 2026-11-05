package main

import (
	"math/rand"
	"runtime"
	"testing"
)

const benchTicks = 1000

func newBenchGame(maxGoRoutines int) *Game {
	rand.New(rand.NewSource(67))
	g := &Game{}
	option := MapOption{
		mapName:     "uk_map.png",
		maskName:    "uk_mask.png",
		densityName: "uk_density_mask.png",
	}
	StartGame(g, option, maxGoRoutines)
	return g
}

func runSim(b *testing.B, maxGoRoutines int) {
	runtime.GOMAXPROCS(runtime.NumCPU()) // always set to all CPU cores to ensure fairness
	for b.Loop() {
		b.StopTimer()
		g := newBenchGame(maxGoRoutines)
		b.StartTimer()

		for range benchTicks {
			GameIter(g)
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*benchTicks)/1000, "µs/tick")
}

func BenchmarkSingleWorker(b *testing.B) {
	runSim(b, 1)
}

func BenchmarkNumCPUWorkers(b *testing.B) {
	runSim(b, runtime.NumCPU()-1)
}

func BenchmarkTwoWorkers(b *testing.B) {
	runSim(b, 2)
}

func BenchmarkThousandWorkers(b *testing.B) {
	runSim(b, 1000)
}
