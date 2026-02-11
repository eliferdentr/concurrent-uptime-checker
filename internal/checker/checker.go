package checker

import (
	"errors"
	"net/http"
	"time"
	"github.com/eliferdentr/concurrent-uptime-checker/internal/model"
)

func CheckURL(url string) model.Result {
	result := model.NewResult(url)

	if url == "" {
		result.Err = errors.New("url is empty")
		return result
	}
	startTime := time.Now()
	response, err := http.Get(url)
	duration := time.Since(startTime)
	result.Duration = duration
	if err != nil {
		result.Err = err
		return result
	}
	defer response.Body.Close()
	result.StatusCode = response.StatusCode
	return result

}
