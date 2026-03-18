package parsers

import (
	"fmt"
	"net/http"

	"parsers/internal/models"

	"github.com/PuerkitoBio/goquery"
)

type SkgmiParser struct{}

func (p SkgmiParser) Name() string {
	return "skgmi"
}

func (p SkgmiParser) GetLatestNews() (*models.News, error) {

	resp, err := http.Get("https://skgmi-gtu.ru/ru")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	item := doc.Find(".news-card__title").First()

	if item.Length() == 0 {
		return nil, fmt.Errorf("news item not found")
	}

	link, exists := item.Find("a").Attr("href")
	if !exists {
		return nil, fmt.Errorf("news link not found")
	}

	title := item.Find("a").Text()
	date := item.Find(".news-card__date news-card__date--sm").First().Text()

	text, err := p.parseNews(link)
	if err != nil {
		return nil, err
	}

	return &models.News{
		Title: title,
		Date:  date,
		Link:  link,
		Text:  text,
	}, nil
}

func (p SkgmiParser) parseNews(link string) (string, error) {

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

	doc.Find(".edn_article p").Each(func(i int, p *goquery.Selection) {
		text += p.Text() + "\n"
	})

	return text, nil
}