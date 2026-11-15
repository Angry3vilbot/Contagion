package main

import (
	"runtime"
	"testing"
)

const benchTicks = 1000

func newBenchGame(maxWorkers int) *Game {
	g := &Game{}
	option := MapOption{
		mapName:     "uk_map.png",
		maskName:    "uk_mask.png",
		densityName: "uk_density_mask.png",
	}
	StartGame(g, option, maxWorkers, true)
	return g
}

func runSim(b *testing.B, maxWorkers int) {
	runtime.GOMAXPROCS(runtime.NumCPU()) // always set to all CPU cores to ensure fairness
	for b.Loop() {
		b.StopTimer()
		runtime.GC() // run GC to prevent it from impacting bench results
		g := newBenchGame(maxWorkers)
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
	runSim(b, runtime.NumCPU())
}

func BenchmarkTwoWorkers(b *testing.B) {
	runSim(b, 2)
}

func BenchmarkThousandWorkers(b *testing.B) {
	runSim(b, 1000)
}
