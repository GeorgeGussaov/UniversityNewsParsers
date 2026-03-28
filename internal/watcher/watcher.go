package watcher

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"parsers/internal/models"

	"github.com/segmentio/kafka-go"
)

type Parser interface {
	Name() string
	GetLatestNews() (*models.News, error)
}

// func Watch(p Parser, interval time.Duration, out chan<- models.News) {

// 	var lastLink string

// 	for {

// 		news, err := p.GetLatestNews()
// 		if err != nil {
// 			log.Println(p.Name(), err)
// 			time.Sleep(interval)
// 			continue
// 		}

// 		if news.Link != lastLink {
// 			lastLink = news.Link

// 			out <- *news
// 		}

// 		time.Sleep(interval)
// 	}
// }
func Watch(ctx context.Context, p Parser, interval time.Duration, out chan<- models.News) {

	var lastLink string

	for {
		select {

			case <-ctx.Done():
				return

			default:
		}

		news, err := p.GetLatestNews()
		if err != nil {
			log.Println(p.Name(), err)
			time.Sleep(interval)
			continue
		}

		if news.Link != lastLink {
			lastLink = news.Link

			out <- *news
		}

		time.Sleep(interval)
	}
}
func Worker(in <-chan models.News, kafkaWriter *kafka.Writer) {

	for news := range in {
		err := kafkaWriter.WriteMessages(context.Background(),
			kafka.Message{
				Key:   []byte(news.Source),
				Value: []byte(formatNews(news)),
			},
		)
		if err != nil {
			log.Println("kafka error:", err)
			continue
		}

		log.Println("Отправлено в Kafka:", news.Title)

		log.Println("==== НОВОСТЬ ====")
		log.Println("Источник:", news.Link)
		log.Println("Заголовок:", news.Title)
		log.Println("Текст:", news.Text)
		log.Println()
	}
}

func formatNews(news models.News) string {
	data, _ := json.Marshal(news)
	return string(data)
}