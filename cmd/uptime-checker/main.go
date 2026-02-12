package main

import (
	"flag"
	"fmt"

	"github.com/eliferdentr/concurrent-uptime-checker/internal/reader"
	"github.com/eliferdentr/concurrent-uptime-checker/internal/worker"
)

func main() {
	workers := flag.Int("workers", 5, "number of workers")
	input := flag.String("input", "urls.txt", "path to urls file")
	

	flag.Parse()

	urls, err := reader.ReadURLs(*input)

	if err != nil {
		panic(err)
	}

	results := worker.Run(*workers, urls)

	for _, r := range results {
		fmt.Printf("url=%s status=%d duration=%s err=%v\n", r.URL, r.StatusCode, r.Duration, r.Err)
	}

}
