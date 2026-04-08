package main

import (
	"log"
	"sync"
	"time"
)
type Result struct {
	URL string
	Err error
	Duration time.Duration
}

func fetchUrl(url string, ch chan<-Result, wg *sync.WaitGroup){
	defer wg.Done()
	start := time.Now()
	// Simulate fetching URL
	time.Sleep(2 * time.Second)
	ch <- Result{URL: url, Duration: time.Since(start)}
	
}

func main(){
	urls := []string {
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.twitter.com",
		"https://www.linkedin.com",
		"https://www.github.com",
	}

	results := make(chan Result)
	wg := sync.WaitGroup{}

	for _, url := range urls{
		wg.Add(1)
		go fetchUrl(url, results, &wg)
	}

	go func(){
		wg.Wait()
		close(results)
	}()

	for result := range results{
		if result.Err != nil{
			log.Printf("Failed: %s -> %v\n", result.URL, result.Err)
			continue
		}

		log.Printf("Finished: %s in %v\n", result.URL, result.Duration)
	}

	log.Println("All URLs processed")
}

