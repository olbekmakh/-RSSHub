package rss

import (
	"encoding/xml"
	"io"
	"net/http"
	"time"
	"rsshub/internal/domain"
)

type rssFeed struct {
	Channel struct {
		Title string `xml:"title"`
		Items []struct {
			Title   string `xml:"title"`
			Link    string `xml:"link"`
			PubDate string `xml:"pubDate"`
			Content string `xml:"description"`
		} `xml:"item"`
	} `xml:"channel"`
}

func ParseFeed(url string) (string, []domain.Article, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var rss rssFeed
	if err := xml.Unmarshal(body, &rss); err != nil {
		return "", nil, err
	}

	var articles []domain.Article
	for _, item := range rss.Channel.Items {
		t, _ := time.Parse(time.RFC1123Z, item.PubDate)
		articles = append(articles, domain.Article{
			Title:   item.Title,
			Link:    item.Link,
			PubDate: t,
			Content: item.Content,
		})
	}
	return rss.Channel.Title, articles, nil
}
