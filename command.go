package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/andriyzaec/gator/internal/database"
	"github.com/google/uuid"
)

type command struct {
	name string
	args []string
}

var bgCtx = context.Background()

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return errors.New("no user input")
	}
	user, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}

	log.Println("User:", user.Name, "logged in")

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return errors.New("no user input")
	}

	name := cmd.args[0]

	existed, _ := s.db.GetUser(context.Background(), name)
	if (existed != database.User{}) {
		return errors.New("user already exist")
	}

	usr, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	})
	if err != nil {
		return err
	}

	s.cfg.SetUser(usr.Name)
	fmt.Println("User:", usr.Name, "created")
	return nil
}

func handlerReset(s *state, _ command) error {
	err := s.db.Reset(context.Background())
	return err
}

func handlerUsers(s *state, _ command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, v := range users {
		if v.Name != s.cfg.CurrentUserName {
			fmt.Println("*", v.Name)
		} else {
			fmt.Println("*", v.Name, "(current)")
		}
	}

	return nil
}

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

	feed, err := s.db.CreateFeed(bgCtx, createFeedParams)
	if err != nil {
		return err
	}

	createFeedFollow := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	_, err = s.db.CreateFeedFollow(bgCtx, createFeedFollow)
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

func handlerFollow(s *state, cmd command, user database.User) error {
	if err := argsValidate(1, cmd.args); err != nil {
		return err
	}

	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(bgCtx, url)
	if err != nil {
		return err
	}

	createFeedFollow := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	_, err = s.db.CreateFeedFollow(bgCtx, createFeedFollow)
	if err != nil {
		return err
	}

	fmt.Println("User:", user.Name, "now following", feed.Name)

	return nil
}

func handlerFollowing(s *state, _ command) error {
	feedsFollow, err := s.db.GetFeedFollowsForUser(bgCtx, s.cfg.CurrentUserName)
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

	feed, err := s.db.GetFeedByURL(bgCtx, feedURL)
	if err != nil {
		return err
	}

	err = s.db.DeleteFeedFollow(bgCtx, database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}

	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	var limit int
	limit, err := strconv.Atoi(cmd.args[0])
	if err != nil {
		limit = 2
	}

	posts, err := s.db.GetPostsForUser(bgCtx, database.GetPostsForUserParams{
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

// Commands

func argsValidate(required int, args []string) error {
	if len(args) < required {
		return errors.New("additional args required")
	}

	return nil
}

type commands struct {
	registeredCommands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	err := c.registeredCommands[cmd.name](s, cmd)
	if err != nil {
		return err
	} else {
		return nil
	}
}

func (c *commands) register(name string, f func(s *state, cmd command) error) {
	c.registeredCommands[name] = f
}
