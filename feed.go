package main

import (
"errors"
"context"
"io"
"net/http"
"encoding/xml"
"html"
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

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	if len(feedURL) == 0 {
		return nil, errors.New("no url entered")
	}
	request, err :=  http.NewRequestWithContext(ctx, "GET", feedURL, nil)
		if err != nil {
			return nil, err
		}
        request.Header.Set("User-Agent", "gator")
	fetchClient := http.Client{}
	response, err := fetchClient.Do(request)
		if err != nil {
			 return nil, err
		}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
		if err != nil {
			 return nil, err
		}
	result := RSSFeed{}
	err = xml.Unmarshal(data, &result)
		if err != nil {
			return nil, err
		}
	result.Channel.Title = html.UnescapeString(result.Channel.Title)
	result.Channel.Description = html.UnescapeString(result.Channel.Description)
	//loop for result.Channel.Item
	for i := range result.Channel.Item {
		result.Channel.Item[i].Title = html.UnescapeString(result.Channel.Item[i].Title)
		result.Channel.Item[i].Description = html.UnescapeString(result.Channel.Item[i].Description)
	}

	return &result, nil
}
