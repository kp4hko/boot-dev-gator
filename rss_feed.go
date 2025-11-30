package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"gator/internal/database"
	"html"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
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
	var feed RSSFeed
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")

	client := http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	err = xml.Unmarshal(body, &feed)
	if err != nil {
		return nil, err
	}
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for _, item := range feed.Channel.Item {
		item.Title = html.UnescapeString(item.Title)
		item.Description = html.UnescapeString(item.Description)
	}
	return &feed, err
}

func scrapeFeeds(s *state) error{
	nextToFetch, err := s.db.GetNextFeedToFetch(
		context.Background(),
	)
	if err != nil {
		return err
	}
	_, err = s.db.MarkFeedFetched(
		context.Background(),
		nextToFetch.ID,
	)
	if err != nil {
		return err
	}
	feed, err := fetchFeed(context.Background(), nextToFetch.Url)
	if err != nil {
		return err
	}
	for _, feedItem := range feed.Channel.Item {
		publishedAt, err := time.Parse(time.RFC1123Z, feedItem.PubDate)
		if err != nil {
			log.Printf("%v", err)
			continue
		}
		_, err = s.db.CreatePost(
			context.Background(),
			database.CreatePostParams{
				ID: uuid.New(),
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
				Title: sql.NullString{
					String: feedItem.Title,
					Valid: true,
				},
				Url: feedItem.Link,
				Description: sql.NullString{
					String: feedItem.Description,
					Valid: true,
				},
				PublishedAt: publishedAt,
				FeedID: nextToFetch.ID,
			},
		)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint \"posts_url_key\"") {
				continue
			}
			log.Printf("%v", err)
		}
	}
	return nil
}