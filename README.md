# Contagion in GO

Agent based contagion simulation made using Go. Choose between UK and Ireland maps and watch the infection spread.

## To run:

1. Download or clone the repository
2. Install [Go](https://go.dev/doc/install)
3. Navigate to the `src` directory
4. Run the simulation using: `go run .`


## To benchmark:

1. Download or clone the repository
2. Install [Go](https://go.dev/doc/install)
3. Navigate to the `src` directory
4. Run the benchmark using: `go test -bench=Bench`, optionally add `-count=5` for multiple runs

### To view the results and comparison:

View existing benchmark results in the `benchmarkResults` directory in the [Python notebook](./benchmarkResults/BenchmarkResults.ipynb). The notebook shows the absolute and relative speed-up between the serial and parallel versions.