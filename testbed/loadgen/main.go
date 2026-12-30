package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type result struct {
	Requests    int64   `json:"requests"`
	Errors      int64   `json:"errors"`
	DurationS   float64 `json:"duration_s"`
	RPS         float64 `json:"rps"`
	Concurrency int     `json:"concurrency"`
	P50Ms       float64 `json:"p50_ms"`
	P95Ms       float64 `json:"p95_ms"`
	P99Ms       float64 `json:"p99_ms"`
	MaxMs       float64 `json:"max_ms"`
	Target      string  `json:"target"`
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := p / 100 * float64(len(sorted)-1)
	lo := int(rank)
	hi := lo + 1
	if hi >= len(sorted) {
		return sorted[lo]
	}
	frac := rank - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

func main() {
	target := flag.String("url", "http://127.0.0.1:8081/api/orders/ord_1001", "target URL")
	concurrency := flag.Int("concurrency", 32, "concurrent workers")
	duration := flag.Duration("duration", 5*time.Second, "load duration")
	warmup := flag.Duration("warmup", 300*time.Millisecond, "warmup duration")
	method := flag.String("method", http.MethodGet, "HTTP method")
	jsonOut := flag.Bool("json", false, "print JSON result")
	flag.Parse()
	if *concurrency < 1 {
		*concurrency = 1
	}
	if *duration <= 0 {
		*duration = 5 * time.Second
	}
	tr := &http.Transport{
		Proxy:               nil,
		MaxIdleConns:        *concurrency * 4,
		MaxIdleConnsPerHost: *concurrency * 2,
		IdleConnTimeout:     60 * time.Second,
		DisableCompression:  true,
	}
	client := &http.Client{Transport: tr, Timeout: 10 * time.Second}
	doOne := func() (float64, bool) {
		req, err := http.NewRequest(*method, *target, nil)
		if err != nil {
			return 0, false
		}
		start := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			return 0, false
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		ms := float64(time.Since(start).Microseconds()) / 1000
		if ms <= 0 {
			ms = 0.001
		}
		return ms, resp.StatusCode >= 200 && resp.StatusCode < 400
	}
	if *warmup > 0 {
		var wg sync.WaitGroup
		stopWarm := time.Now().Add(*warmup)
		for w := 0; w < *concurrency; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for time.Now().Before(stopWarm) {
					_, _ = doOne()
				}
			}()
		}
		wg.Wait()
	}
	var total, errs atomic.Int64
	start := time.Now()
	deadline := start.Add(*duration)
	latencies := make([][]float64, *concurrency)
	var wg sync.WaitGroup
	for w := 0; w < *concurrency; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			local := make([]float64, 0, 4096)
			for time.Now().Before(deadline) {
				ms, ok := doOne()
				total.Add(1)
				if !ok {
					errs.Add(1)
					continue
				}
				local = append(local, ms)
			}
			latencies[w] = local
		}(w)
	}
	wg.Wait()
	elapsed := time.Since(start).Seconds()
	all := make([]float64, 0, int(total.Load()))
	for _, ls := range latencies {
		all = append(all, ls...)
	}
	sort.Float64s(all)
	res := result{
		Requests: total.Load(), Errors: errs.Load(), DurationS: elapsed,
		RPS: float64(total.Load()) / elapsed, Concurrency: *concurrency,
		P50Ms: percentile(all, 50), P95Ms: percentile(all, 95), P99Ms: percentile(all, 99),
		Target: *target,
	}
	if len(all) > 0 {
		res.MaxMs = all[len(all)-1]
	}
	if *jsonOut {
		b, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(b))
	} else {
		fmt.Printf("loadgen target=%s concurrency=%d duration=%.3fs requests=%d errors=%d rps=%.1f p50=%.3fms p95=%.3fms p99=%.3fms max=%.3fms\n",
			res.Target, res.Concurrency, res.DurationS, res.Requests, res.Errors, res.RPS, res.P50Ms, res.P95Ms, res.P99Ms, res.MaxMs)
	}
	if res.Errors > 0 || res.RPS < 5000 {
		os.Exit(1)
	}
}
