package main

import (
	"log"
	"rateLimiter/internal/config"
	"sync"
)

func main() {
	err := config.LoadDefault()
	if err != nil {
		log.Fatalf("Initial config load failed: %v", err)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go config.LoadConfigWorker()
	wg.Wait()
	//currently we are just waiting forever here, need to fix it.
}
