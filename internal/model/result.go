package model

import "time"

//result struct of an uptime check
type Result struct {
	URL        string `json:"url"`
	StatusCode int    `json:"status_code"`
	Duration   time.Duration `json:"duration"`
	Err error `json:"-"`
}

func NewResult (url string) Result {
	return Result{
		URL: url,
	}
}
