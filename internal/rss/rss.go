package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error){
	req, err := http.NewRequest("GET", feedURL, nil); if err != nil{
		return &RSSFeed{}, fmt.Errorf("network error: %w", err)
	}
	req.Header.Set("user-agent", "gator")
	res, err := http.DefaultClient.Do(req); if err != nil {
		return &RSSFeed{}, fmt.Errorf("error while fetching from %q: %w", feedURL, err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body); if err != nil {
		return &RSSFeed{}, fmt.Errorf("error reading response: %w", err)
	}
	feeds := RSSFeed{}
	err = xml.Unmarshal(data, &feeds); if err != nil {
		return &feeds, fmt.Errorf("failed to parse response: %w", err)
	}
	feeds.Channel.Title = html.UnescapeString(feeds.Channel.Title)
	feeds.Channel.Description = html.UnescapeString(feeds.Channel.Description)
	for i := range len(feeds.Channel.Item) {
		feeds.Channel.Item[i].Title = html.UnescapeString(feeds.Channel.Item[i].Title)
		feeds.Channel.Item[i].Description = html.UnescapeString(feeds.Channel.Item[i].Description)
	}
	return &feeds, nil
}