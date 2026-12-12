package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/ethanefung/gator/internal/database"
)

func handlerFetchFeed(s *state, cmd command) error {
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("Usage: gator addfeed <feed_name> <feed_url>")
	}
	feedName, feedURL := cmd.args[0], cmd.args[1]
	_, err := fetchFeed(context.Background(), feedURL)
	if err != nil {
		return err
	}
	record, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		Name:   feedName,
		Url:    feedURL,
		UserID: user.ID,
	})
	if err != nil {
		return err
	}
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: record.ID,
	})
	if err != nil {
		return err
	}
	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Usage: gator feeds")
	}
	feeds, err := s.db.ListFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Printf("* %s (%s)\n", feed.Name, feed.Url)
		fmt.Printf("  User: %s\n", feed.UserName)
	}
	return nil
}

func handlerFollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: gator follow <feed_url>")
	}
	url := cmd.args[0]
	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		return err
	}
	row, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}
	fmt.Printf("User '%s' is now following feed '%s'\n", row.UserName, row.FeedName)
	return nil
}

func handlerFollowingFeeds(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Usage: gator following")
	}
	following, err := s.db.ListUserFeedFollows(context.Background(), user.Name)
	if err != nil {
		return err
	}
	for _, row := range following {
		fmt.Printf("* %s\n", row.FeedName)
	}
	return nil
}

func handlerUnfollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: gator unfollow <feed_url>")
	}
	url := cmd.args[0]
	if err := s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		Url:    url,
	}); err != nil {
		return err
	}
	return nil
}

func handlerScrapeFeeds(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: gator agg <time_between_reqs>")
	}
	duration, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}
	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := scrapeFeeds(s); err != nil {
				return err
			}
		case <-s.done:
			return nil
		}
	}
}

func handlerBrowseFeeds(s *state, cmd command, user database.User) error {
	limit := 2
	var err error
	if len(cmd.args) > 0 {
		limit, err = strconv.Atoi(cmd.args[0])
	}
	if err != nil {
		return fmt.Errorf("Usage: gator browse [item_limit]")
	}

	posts, err := s.db.ListUserPosts(context.Background(), database.ListUserPostsParams{
		UserID: user.ID,
		Limit:  int32(limit),
		Offset: 0,
	})
	if err != nil {
		return err
	}
	for _, post := range posts {
		fmt.Printf("* %s\n  %s\n  %s\n", post.Title, post.Url, post.PublishedAt.Format(time.RFC1123))
		if post.Description.Valid {
			fmt.Printf("  %s\n", post.Description.String)
		}
	}
	return nil
}
