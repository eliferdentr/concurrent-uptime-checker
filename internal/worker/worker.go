package worker

import (
	"sync"

	"github.com/eliferdentr/concurrent-uptime-checker/internal/checker"
	"github.com/eliferdentr/concurrent-uptime-checker/internal/model"
)

//waits for the jobs channel, if a url comes then runs CheckURL function and writes the result to results channel
//starting workers mean starting goroutine :)))
func Worker (id int, jobs <-chan string, results chan<- model.Result, wg *sync.WaitGroup)  {
	defer wg.Done()
	for url := range jobs {
		results <- checker.CheckURL(url)
	}
}