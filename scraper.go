package main

import (
	"context"
	"fmt"
	"time"

	"github.com/andriyzaec/gator/internal/database"
	"github.com/andriyzaec/gator/internal/rss"
	"github.com/google/uuid"
)

func scrapeFeeds(s *state) {
	feedToFetch, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	feed, err := rss.FetchFeed(context.Background(), feedToFetch.Url)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	err = s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		ID:        feedToFetch.ID,
		UpdatedAt: time.Now(),
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	bgCtx = context.Background()
	parsedCount := 0
	for _, v := range feed.Channel.Item {
		parsedItem, err := parseItem(feedToFetch.ID, v)
		if err != nil {
			fmt.Println("can't parse item", v.Title, "reason:", err)
			continue
		}
		_, err = s.db.CreatePost(bgCtx, parsedItem)
		if err != nil {
			fmt.Println("can't store item", v.Title, "reason:", err)
			continue
		}
	}
	fmt.Println("Stored", parsedCount, "from", feed.Channel.Title)
}

func parseItem(feedId uuid.UUID, item rss.RSSItem) (database.CreatePostParams, error) {
	parsedDate, err := parseRSSDate(item.PubDate)
	if err != nil {
		return database.CreatePostParams{}, err
	}
	return database.CreatePostParams{
		Title:       item.Title,
		Url:         item.Link,
		Description: item.Description,
		PublishedAt: parsedDate,
		FeedID:      feedId,
	}, nil
}

func parseRSSDate(dateStr string) (time.Time, error) {
	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC3339,
	}

	for _, layout := range formats {
		if t, err := time.Parse(layout, dateStr); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unknown format of %s", dateStr)
}
