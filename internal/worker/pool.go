package worker

import (
	"fmt"

	"github.com/eliferdentr/concurrent-uptime-checker/internal/model"
)

// orchastrates the jobs
func Run(workerCount int, urls []string) []model.Result {
	jobs := make(chan string)
	results := make(chan model.Result)

	for i := 0; i < workerCount; i++ {
		go Worker(i, jobs, results)
	}

	for i := 0; i < len(urls); i++ {
		jobs <- url
	}
	close(jobs)
	for i := 0; i < len(urls); i++ {
		res := <-results
		fmt.Printf("%+v\n", res)
	}

}
