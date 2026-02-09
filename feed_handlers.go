package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/andriyzaec/gator/internal/database"
	"github.com/google/uuid"
)

func handlerAgg(s *state, cmd command) error {
	if err := argsValidate(1, cmd.args); err != nil {
		return err
	}

	timeBetweenReqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Println("Collecting feeds every", cmd.args[0])
	ticker := time.NewTicker(timeBetweenReqs)

	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if err := argsValidate(2, cmd.args); err != nil {
		return err
	}

	name := cmd.args[0]
	url := cmd.args[1]

	createFeedParams := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), createFeedParams)
	if err != nil {
		return err
	}

	createFeedFollow := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	_, err = s.db.CreateFeedFollow(context.Background(), createFeedFollow)
	if err != nil {
		return err
	}

	return err
}

func handlerFeeds(s *state, _ command) error {
	allFeeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, v := range allFeeds {
		fmt.Println("Name:", v.Name)
		fmt.Println("URL:", v.Url)
		fmt.Println("User:", v.UserName)
		fmt.Println()
	}

	return err
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	var limit int
	limit, err := strconv.Atoi(cmd.args[0])
	if err != nil {
		limit = 2
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return err
	}

	for _, p := range posts {
		fmt.Println(p.Title)
		fmt.Println(p.PublishedAt.Format("2006/01/02 15:04:05"))
		fmt.Println(p.Url)
		fmt.Println()
	}

	return nil
}
