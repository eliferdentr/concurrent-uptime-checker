package reader

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

func ReadURLs(path string) ([]string, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("file path cannot be empty")
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
 
	const maxLineSize = 1024 * 1024 // 1MB
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, maxLineSize)

	urls := make([]string, 0)

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}

	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", path, err)
	}

	if len(urls) == 0 {
		return nil, fmt.Errorf("no urls found in %s", path)
	}

	return urls, nil

}
