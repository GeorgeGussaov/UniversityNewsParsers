package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"parsers/internal/models"
	"parsers/internal/parsers"
	"parsers/internal/watcher"
	"sync"
	"syscall"
	"time"

	"github.com/segmentio/kafka-go"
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
		parsers.TestParser{},
	}

	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.Background())

	broker := os.Getenv("KAFKA_BROKER")

	conn, err := kafka.Dial("tcp", "kafka:9092")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	conn.CreateTopics(kafka.TopicConfig{
		Topic:             "news",
		NumPartitions:     1,
		ReplicationFactor: 1,
	})

	kafkaWriter := &kafka.Writer{
		Addr:     kafka.TCP(broker),
		Topic:    "news",
		Balancer: &kafka.LeastBytes{},
	}

	waitForKafka(broker)

	// worker
	wg.Add(1)
	go func() {
		defer wg.Done()
		watcher.Worker(newsChan, kafkaWriter)
	}()

	// watchers
	for _, p := range parsersList {

		wg.Add(1)

		go func(p Parser) {
			defer wg.Done()

			watcher.Watch(ctx, p, 10 * time.Second, newsChan)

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

func waitForKafka(broker string) {
	for {
		conn, err := net.Dial("tcp", broker)
		if err == nil {
			conn.Close()
			log.Println("Kafka is ready")
			return
		}
		log.Println("Waiting for Kafka...")
		time.Sleep(2 * time.Second)
	}
}