package parsers

import (
	"fmt"
	"net/http"
	"regexp"
	"time"

	"parsers/internal/models"

	"github.com/PuerkitoBio/goquery"
)

type SogmaParser struct{}

func (p SogmaParser) Name() string {
	return "СОГМА"
}

func (p SogmaParser) GetLatestNews() (*models.News, error) {

	resp, err := http.Get("https://sogma.ru/")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	item := doc.Find(".content_header_list").First()

	if item.Length() == 0 {
		return nil, fmt.Errorf("news item not found")
	}

	onclick, _ := item.Attr("onclick") //в онклике айдишка новости

    re := regexp.MustCompile(`\d+`)
    id := re.FindString(onclick)

	link := "https://sogma.ru/?page[common]=content&id=" + id

	title := item.Text()
	date := time.Now().Format("02.01.2006")	//у них на сайте время бывает в формате "сегодня в 12:01", поэтому тупо берем сегодняшнее число

	text, imgLinks, err := p.parseNews(link)
	if err != nil {
		return nil, err
	}

	return &models.News{
		Source: p.Name(),
		Title: title,
		Date:  date,
		Link:  link,
		Text:  text,
		ImagesLinks: imgLinks,
	}, nil
}

func (p SogmaParser) parseNews(link string) (string, []string,error) {

	resp, err := http.Get(link)
	if err != nil {
		return "", nil,err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", nil,err
	}

	var text string
	doc.Find(".content_body p").Each(func(i int, s *goquery.Selection) {
		text += s.Text() + "\n"
	})
	var hrefs []string
	doc.Find(".attach_image_wrapper img").Each(func(i int, s *goquery.Selection) {
		img, exists := s.Attr("src")
		img = "https://sogma.ru"+img
		if exists {
			hrefs = append(hrefs, img)
		}
	})

	return text, hrefs, nil
}