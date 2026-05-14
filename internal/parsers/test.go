package parsers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"parsers/internal/models"
	"time"
)

type TestParser struct{}

func (p TestParser) Name() string {
    return "ЛК СОГУ"
}

type newsResponse struct {
    Data []struct {
        ID     int    `json:"id"`
        Title  string `json:"title"`
        Body   string `json:"body"`
        Date   string `json:"created_at"`
        Photos []struct {
            URL string `json:"url"`
        } `json:"photos"`
    } `json:"data"`
}

func (p TestParser) GetLatestNews() (*models.News, error) {
    resp, err := makeRequest("https://betterlk.ru/api/v1/news?page=1&per_page=1")
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var result newsResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    if len(result.Data) == 0 {
        return nil, fmt.Errorf("news item not found")
    }

    item := result.Data[0]

    var hrefs []string
    for _, photo := range item.Photos {
        hrefs = append(hrefs, photo.URL)
    }

    return &models.News{
        Source:      p.Name(),
        Title:       item.Title,
        Date:        formatDate(item.Date),
        Link:        fmt.Sprintf("https://betterlk.ru/news/%d", item.ID),
        Text:        item.Body,
        ImagesLinks: hrefs,
    }, nil
}

func makeRequest(url string) (*http.Response, error) {
    client := &http.Client{}
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return nil, err
    }
    req.Header.Set("Authorization", "Bearer 51|k6qm2F7nwrUeokye4voeCJBzTHQcGHera2bOr6Yt184f2ab5")
    req.Header.Set("User-Agent", "Mozilla/5.0")
    return client.Do(req)
}


func formatDate(dateStr string) string {
    t, err := time.Parse(time.RFC3339, dateStr)
    if err != nil {
        return dateStr // если не распарсилось — вернём как есть
    }
    return t.Format("02.01.2006")
}