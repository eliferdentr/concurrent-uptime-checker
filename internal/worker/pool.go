package worker

import (
	"sync"

	"github.com/eliferdentr/concurrent-uptime-checker/internal/model"
)

// orchastrates the jobs
func Run(workerCount int, urls []string) []model.Result {
	jobs := make(chan string, len(urls))
	results := make(chan model.Result)
	var wg sync.WaitGroup
	wg.Add(workerCount)
	resultsArr := make([]model.Result, 0, len(urls))

	for i := 0; i < workerCount; i++ {
		go Worker(i, jobs, results, &wg)
	}

	for _, url := range urls {
		jobs <- url
	}
	close(jobs)

	go func () {
	wg.Wait()
	close(results)
	}()

	for val := range results {
		resultsArr = append(resultsArr, val)
	}
	return resultsArr
}
