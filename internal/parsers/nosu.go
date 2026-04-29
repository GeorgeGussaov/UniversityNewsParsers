package parsers

import (
	"fmt"
	"net/http"

	"parsers/internal/models"

	"github.com/PuerkitoBio/goquery"
)

type NosuParser struct{}

func (p NosuParser) Name() string {
	return "СОГУ"
}

func (p NosuParser) GetLatestNews() (*models.News, error) {

	resp, err := http.Get("https://www.nosu.ru/")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	item := doc.Find(".item").Has(".title a").First()

	if item.Length() == 0 {
		return nil, fmt.Errorf("news item not found")
	}

	link, exists := item.Find(".title a").Attr("href")
	if !exists {
		return nil, fmt.Errorf("news link not found")
	}

	title := item.Find(".title a").Text()
	date := item.Find(".date").Text()

	text, hrefs, err := p.parseNews(link)
	if err != nil {
		return nil, err
	}

	return &models.News{
		Source: p.Name(),
		Title: title,
		Date:  date,
		Link:  link,
		Text:  text,
		ImagesLinks: hrefs,
	}, nil
}

func (p NosuParser) parseNews(link string) (string, []string, error) {

	resp, err := http.Get(link)
	if err != nil {
		return "",nil, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", nil, err
	}

	var text string

	doc.Find(".main-content .content-text p").Each(func(i int, s *goquery.Selection) {

		if i == 0 {
			return
		}

		text += s.Text() + "\n"
	})
	var hrefs []string = []string{}
	doc.Find("a.thumbnail").Each(func(i int, s *goquery.Selection) {
		img, exists := s.Attr("href")
		if exists {
			hrefs = append(hrefs, img)
		}
	})


	return text,hrefs, nil
}