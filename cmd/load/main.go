package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
)

const (
	baseURL    = "http://localhost:8080"
	routines   = 50
	perRoutine = 20
)

type storeRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type statsResponse struct {
	Requests      int64 `json:"requests"`
	Keys          int   `json:"keys"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}

func main() {
	client := &http.Client{}
	var wg sync.WaitGroup
	var sent, failed atomic.Int64

	for g := 0; g < routines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < perRoutine; i++ {
				key := fmt.Sprintf("k-%d-%d", g, i)
				body, _ := json.Marshal(storeRequest{Key: key, Value: key})
				resp, err := client.Post(baseURL+"/data", "application/json", bytes.NewReader(body))
				if err != nil {
					failed.Add(1)
					continue
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode == http.StatusCreated {
					sent.Add(1)
				} else {
					failed.Add(1)
				}
			}
		}(g)
	}
	wg.Wait()

	resp, err := client.Get(baseURL + "/stats")
	if err != nil {
		fmt.Println("stats failed:", err)
		return
	}
	defer resp.Body.Close()

	var stats statsResponse
	json.NewDecoder(resp.Body).Decode(&stats)
	fmt.Printf("sent: %d (failed: %d)\n", sent.Load(), failed.Load())
	fmt.Printf("server: requests=%d keys=%d uptime=%ds\n",
		stats.Requests, stats.Keys, stats.UptimeSeconds)
}
