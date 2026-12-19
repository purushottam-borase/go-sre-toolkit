
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"
)

type result struct {
	latency time.Duration
	ok      bool
}

func check(ctx context.Context, url string, out chan<- result) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		out <- result{latency: time.Since(start), ok: false}
		return
	}
	resp.Body.Close()
	out <- result{latency: time.Since(start), ok: resp.StatusCode < 500}
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(p / 100 * float64(len(sorted)-1))
	return sorted[idx]
}

// errorBudgetConsumedPct returns how much of the monthly error budget a
// measured availability would consume if it held for the whole window.
// Example: SLO 99.9% (budget 0.1%), measured 99.95% -> 50% of budget consumed.
func errorBudgetConsumedPct(availabilityPct, sloPct float64) float64 {
	budget := (100 - sloPct) / 100 // e.g. 0.001 for 99.9%
	if budget <= 0 {
		return 0
	}
	errorRatio := (100 - availabilityPct) / 100
	return errorRatio / budget * 100
}

func main() {
	url := flag.String("url", "https://example.com", "URL to check")
	n := flag.Int("n", 50, "number of checks")
	workers := flag.Int("workers", 10, "concurrent workers")
	slo := flag.Float64("slo", 99.9, "availability SLO percent for error-budget math")
	flag.Parse()
	if *n <= 0 {
		fmt.Println("n must be > 0")
		return
	}
	if *workers <= 0 {
		*workers = 1
	}
	if *workers > *n {
		*workers = *n
	}

	jobs := make(chan struct{}, *n)
	results := make(chan result, *n)
	var wg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				check(ctx, *url, results)
				cancel()
			}
		}()
	}
	for i := 0; i < *n; i++ {
		jobs <- struct{}{}
	}
	close(jobs)
	wg.Wait()
	close(results)

	var lat []time.Duration
	ok := 0
	for r := range results {
		lat = append(lat, r.latency)
		if r.ok {
			ok++
		}
	}
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	avail := float64(ok) / float64(*n) * 100
	fmt.Printf("checks=%d availability=%.2f%% p50=%s p95=%s p99=%s\n",
		*n, avail, percentile(lat, 50), percentile(lat, 95), percentile(lat, 99))
	fmt.Printf("SLO %.2f%% error budget consumed (if sustained): %.1f%% of monthly budget\n",
		*slo, errorBudgetConsumedPct(avail, *slo))
}
