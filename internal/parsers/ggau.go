package parsers

import (
	"fmt"
	"net/http"

	"parsers/internal/models"

	"github.com/PuerkitoBio/goquery"
)

type GgauParser struct{}

func (p GgauParser) Name() string {
	return "ggau"
}

func (p GgauParser) GetLatestNews() (*models.News, error) {

	resp, err := http.Get("https://www.gorskigau.ru/")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	item := doc.Find(".nm-curr").First()

	if item.Length() == 0 {
		return nil, fmt.Errorf("news item not found")
	}

	link, exists := item.Attr("href")
	if !exists {
		return nil, fmt.Errorf("news link not found")
	}

	title := item.Find(".nm-title").Text()
	date := item.Find(".nm-date").Text()

	text, err := p.parseNews(link)
	if err != nil {
		return nil, err
	}

	return &models.News{
		Source: p.Name(),
		Title: title,
		Date:  date,
		Link:  link,
		Text:  text,
	}, nil
}

func (p GgauParser) parseNews(link string) (string, error) {

	resp, err := http.Get(link)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", err
	}

	var text string

	doc.Find(".component p").Each(func(i int, s *goquery.Selection) {

		text += s.Text() + "\n"
	})

	return text, nil
}