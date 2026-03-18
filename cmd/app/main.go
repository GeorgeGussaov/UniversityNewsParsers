package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"parsers/internal/models"
	"parsers/internal/parsers"
	"parsers/internal/watcher"
	"sync"
	"syscall"
	"time"
)

type Parser interface {
	Name() string
	GetLatestNews() (*models.News, error)
}

func main() {

	newsChan := make(chan models.News)

	parsersList := []Parser{
		parsers.NosuParser{},
		parsers.SkgmiParser{},
		parsers.SogmaParser{},
		parsers.GgauParser{},
	}

	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.Background())

	// worker
	wg.Add(1)
	go func() {
		defer wg.Done()
		watcher.Worker(newsChan)
	}()

	// watchers
	for _, p := range parsersList {

		wg.Add(1)

		go func(p Parser) {
			defer wg.Done()

			watcher.Watch(ctx, p, time.Minute, newsChan)

		}(p)
	}

	// graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop

	log.Println("Shutting down...")

	cancel()
	close(newsChan)

	wg.Wait()
}