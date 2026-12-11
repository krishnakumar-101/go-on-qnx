// Load drives the servo gateway over HTTP. It runs on the QNX guest, so the
// example needs no other client there.
//
//	load -get /state               print one response
//	load -post '/target?deg=90'    send one request
//	load -d 10s -c 8 -churn-mb 16  request /state from 8 clients and make
//	                               the gateway allocate 16 MB per request
//	                               from one more, for 10 seconds
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	base := flag.String("url", "http://127.0.0.1:8080", "gateway address")
	get := flag.String("get", "", "GET this path once and print the body")
	post := flag.String("post", "", "POST to this path once")
	d := flag.Duration("d", 10*time.Second, "how long to generate load")
	c := flag.Int("c", 8, "concurrent /state clients")
	churn := flag.Int("churn-mb", 16, "megabytes of garbage per /churn request; 0 disables")
	flag.Parse()

	client := &http.Client{Timeout: 30 * time.Second}
	once := func(method, path string) {
		req, err := http.NewRequest(method, *base+path, nil)
		if err != nil {
			fatal(err)
		}
		resp, err := client.Do(req)
		if err != nil {
			fatal(err)
		}
		defer resp.Body.Close()
		if _, err := io.Copy(os.Stdout, resp.Body); err != nil {
			fatal(err)
		}
		if resp.StatusCode >= 300 {
			fatal(fmt.Errorf("%s %s: %s", method, path, resp.Status))
		}
	}
	switch {
	case *get != "":
		once("GET", *get)
		return
	case *post != "":
		once("POST", *post)
		return
	}

	var requests, failures atomic.Int64
	deadline := time.Now().Add(*d)
	var wg sync.WaitGroup
	worker := func(path string) {
		defer wg.Done()
		for time.Now().Before(deadline) {
			resp, err := client.Get(*base + path)
			if err != nil {
				failures.Add(1)
				continue
			}
			_, readErr := io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if readErr != nil || resp.StatusCode != http.StatusOK {
				failures.Add(1)
			}
			requests.Add(1)
		}
	}
	for range *c {
		wg.Add(1)
		go worker("/state")
	}
	if *churn > 0 {
		wg.Add(1)
		go worker(fmt.Sprintf("/churn?mb=%d", *churn))
	}
	wg.Wait()
	fmt.Printf("%d requests in %v, %d failed\n", requests.Load(), *d, failures.Load())
	if failures.Load() > 0 {
		os.Exit(1)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "load:", err)
	os.Exit(1)
}
