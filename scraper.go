package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/andriyzaec/gator/internal/database"
	"github.com/andriyzaec/gator/internal/rss"
	"github.com/google/uuid"
	"github.com/lib/pq"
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

	storedCount := 0
	for _, v := range feed.Channel.Item {
		parsedItem, err := parseItem(feedToFetch.ID, v)
		if err != nil {
			fmt.Println("can't parse item", v.Title, "reason:", err)
			continue
		}
		_, err = s.db.CreatePost(context.Background(), parsedItem)
		if err != nil {
			var psqlErr *pq.Error
			// if key dublicate, continue to next one
			if errors.As(err, &psqlErr); psqlErr.Code == "23505" {
				continue
			} else {
				fmt.Println("can't store item", v.Title, "reason:", err)
			}

			continue
		}
	}
	if storedCount > 0 {
		fmt.Println("Stored fresh entries", storedCount, "from", feed.Channel.Title)
	} else {
		fmt.Println("No new entries to store")
	}
}

func parseItem(feedID uuid.UUID, item rss.RSSItem) (database.CreatePostParams, error) {
	parsedDate, err := parseRSSDate(item.PubDate)
	if err != nil {
		return database.CreatePostParams{}, err
	}
	return database.CreatePostParams{
		Title:       item.Title,
		Url:         item.Link,
		Description: item.Description,
		PublishedAt: parsedDate,
		FeedID:      feedID,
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
