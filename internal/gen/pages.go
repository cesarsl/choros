package main

import (
	"errors"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const maxPageSize = 16 << 20

// Upstream sites sometimes time out from CI runners. Tests replace the delays.
var retryDelays = []time.Duration{3 * time.Second, 10 * time.Second}

// pageRequest is a GET of url, or a form POST when form is set.
type pageRequest struct {
	url    string
	form   url.Values
	header http.Header
}

// statusError reports a response other than 200 OK.
type statusError struct {
	code   int
	status string
}

func (e statusError) Error() string { return "HTTP status " + e.status }

func isNotFound(err error) bool {
	var status statusError
	return errors.As(err, &status) && status.code == http.StatusNotFound
}

type pageResult struct {
	data []byte
	err  error
}

// fetchPage retries network errors, HTTP 429 and server errors. Other statuses
// are final, since repeating the request would not change them.
func fetchPage(client *http.Client, p pageRequest) ([]byte, error) {
	for attempt := 0; ; attempt++ {
		data, retry, err := requestPage(client, p)
		if err == nil || !retry || attempt == len(retryDelays) {
			return data, err
		}
		time.Sleep(retryDelays[attempt])
	}
}

func requestPage(client *http.Client, p pageRequest) (data []byte, retry bool, err error) {
	method, body := http.MethodGet, io.Reader(nil)
	if p.form != nil {
		method, body = http.MethodPost, strings.NewReader(p.form.Encode())
	}
	req, err := http.NewRequest(method, p.url, body)
	if err != nil {
		return nil, false, err
	}
	maps.Copy(req.Header, p.header)
	if p.form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		retry := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		return nil, retry, statusError{resp.StatusCode, resp.Status}
	}
	data, err = io.ReadAll(io.LimitReader(resp.Body, maxPageSize+1))
	if err != nil {
		return nil, true, err
	}
	if len(data) > maxPageSize {
		return nil, false, errors.New("oversized response")
	}
	return data, false, nil
}

// fetchPages fetches every page at the same time, so one slow site does not
// delay the others.
func fetchPages(client *http.Client, pages map[string]pageRequest) map[string]pageResult {
	results := make(map[string]pageResult, len(pages))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for id, page := range pages {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data, err := fetchPage(client, page)
			mu.Lock()
			defer mu.Unlock()
			results[id] = pageResult{data, err}
		}()
	}
	wg.Wait()
	return results
}
