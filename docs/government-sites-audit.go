//go:build ignore

// Run go run docs/government-sites-audit.go > sites-report.csv to recheck
// country and territory links. This does not change the review decisions.
package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/tabularium-orbis/choros"
)

var client = http.Client{
	Timeout: 22 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || req.URL.User != nil || len(via) > 5 {
			return http.ErrUseLastResponse
		}
		return nil
	},
}

func probe(url string) string {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "request-error"
	}
	if request.URL.Scheme != "https" {
		return "insecure-http"
	}
	resp, err := client.Do(request)
	if err != nil {
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return "timeout"
		}
		return "request-error"
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, io.LimitReader(resp.Body, 256<<10)); err != nil {
		return "read-error"
	}
	return strconv.Itoa(resp.StatusCode)
}

func main() {
	var rows [][]string
	checked := time.Now().UTC().Format(time.DateOnly)
	for _, c := range choros.All() {
		for _, site := range c.GovernmentSites() {
			rows = append(rows, []string{string(c.Alpha2), site.URL, checked, ""})
		}
	}
	jobs := make(chan []string)
	var workers sync.WaitGroup
	for range 6 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for row := range jobs {
				row[3] = probe(row[1])
			}
		}()
	}
	for _, row := range rows {
		jobs <- row
	}
	close(jobs)
	workers.Wait()
	out := csv.NewWriter(os.Stdout)
	if err := out.Write([]string{"iso2", "url", "checked_on", "response"}); err != nil {
		log.Fatal(err)
	}
	if err := out.WriteAll(rows); err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "Checked %d candidate URLs. Review content and redirects before updating evidence.\n", len(rows))
}
