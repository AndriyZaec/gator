package main

import (
	"context"
	"fmt"

	"github.com/andriyzaec/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if err := argsValidate(1, cmd.args); err != nil {
		return err
	}

	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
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

	fmt.Println("User:", user.Name, "now following", feed.Name)

	return nil
}

func handlerFollowing(s *state, _ command) error {
	feedsFollow, err := s.db.GetFeedFollowsForUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	if len(feedsFollow) < 1 {
		fmt.Println("No followings for", s.cfg.CurrentUserName)
		return nil
	}

	fmt.Println("Followed feeds by", s.cfg.CurrentUserName)

	for _, v := range feedsFollow {
		fmt.Println(v.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if err := argsValidate(1, cmd.args); err != nil {
		return err
	}

	feedURL := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), feedURL)
	if err != nil {
		return err
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}

	return nil
}
