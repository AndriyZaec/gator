package main

import (
	"context"
	"fmt"
	"time"

	"github.com/andriyzaec/gator/internal/database"
	"github.com/andriyzaec/gator/internal/rss"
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

	for _, v := range feed.Channel.Item {
		fmt.Println(v.Title)
	}
}
