package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	if runtime.GOOS != "qnx" || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") {
		panic("expected qnx/amd64 or qnx/arm64")
	}

	const workers = 10_000
	results := make(chan []byte, workers)
	deadline := time.After(30 * time.Second)
	for worker := 0; worker < workers; worker++ {
		go func(id int) {
			time.Sleep(2 * time.Millisecond)
			data := make([]byte, 256)
			data[0] = byte(id)
			data[1] = byte(id >> 8)
			results <- data
		}(worker)
	}

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	runtime.GC()
	runtime.ReadMemStats(&after)
	if after.NumGC <= before.NumGC {
		panic("explicit GC did not complete")
	}

	seen := make([]bool, workers)
	for range workers {
		select {
		case data := <-results:
			id := int(data[0]) | int(data[1])<<8
			if id >= workers || seen[id] {
				panic("invalid or duplicate worker result")
			}
			seen[id] = true
		case <-deadline:
			panic("workers timed out")
		}
	}

	timer := time.After(time.Millisecond)
	select {
	case <-timer:
		fmt.Printf("PASS %d goroutines, channel results, Sleep, After, explicit GC (%s/%s)\n",
			workers, runtime.GOOS, runtime.GOARCH)
	case <-deadline:
		panic("timer timed out")
	}
}
