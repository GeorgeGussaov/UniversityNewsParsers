package watcher

import (
	"context"
	"log"
	"time"

	"parsers/internal/models"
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
func Worker(in <-chan models.News) {

	for news := range in {

		log.Println("==== НОВОСТЬ ====")
		log.Println("Источник:", news.Link)
		log.Println("Заголовок:", news.Title)
		log.Println("Текст:", news.Text)
		log.Println()
	}
}