package parsers

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"

	"parsers/internal/models"

	"github.com/PuerkitoBio/goquery"
)

type SkgmiParser struct{}

func (p SkgmiParser) Name() string {
	return "СКГМИ"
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

	item := doc.Find(".news-card__inner").First()

	if item.Length() == 0 {
		return nil, fmt.Errorf("news item not found")
	}

	link, exists := item.Find("a").Attr("href")
	if !exists {
		return nil, fmt.Errorf("news link not found")
	}

	title := item.Find("a").Text()
	date := item.Find(".news-card__date").Text()

	text, imgsLinks, err := p.parseNews(link)
	if err != nil {
		return nil, err
	}

	normalizeLink, err := formatLink(link)
	if err != nil{
		normalizeLink = link
		log.Print(err)
	}
	return &models.News{
		Source: p.Name(),
		Title: title,
		Date:  date,
		Link:  normalizeLink,
		Text:  text,
		ImagesLinks: imgsLinks,
	}, nil
}

func (p SkgmiParser) parseNews(link string) (string, []string, error) {

	resp, err := http.Get(link)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", nil, err
	}

	var text string

	var hrefs []string

	doc.Find(".edn_article p").Each(func(i int, s *goquery.Selection) {
		text += s.Text() + "\n"
	})

	doc.Find(".edn_article_gallery a").Each(func(i int, s *goquery.Selection) {
		img, exists := s.Attr("href")
		img = "https://skgmi-gtu.ru"+img
		if exists {
			hrefs = append(hrefs, img)
		}
	})

	return text, hrefs, nil
}
//ГМИ дважды иногда одну и ту же новость под разными ссылками выдает. С www и без, так что всё меняем на без www
func formatLink(rawURL string) (string, error) {
    u, err := url.Parse(rawURL)
    if err != nil {
        return "", err
    }
    displayHost := strings.TrimPrefix(u.Host, "www.")
    return displayHost + u.RequestURI(), nil
}