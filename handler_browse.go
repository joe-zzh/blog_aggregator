package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/joe-zzh/blog_aggregator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.args) > 1 {
		return errors.New("usage: browse [limit]")
	}

	limit := 2
	if len(cmd.args) == 1 {
		n, err := strconv.Atoi(cmd.args[0])
		if err != nil || n <= 0 {
			return fmt.Errorf("invalid limit: %q", cmd.args[0])
		}
		limit = n
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return err
	}

	if len(posts) == 0 {
		fmt.Println("no posts yet — run `gator agg 1m` first")
		return nil
	}

	for _, p := range posts {
		fmt.Printf("* %s\n", p.Title)
		fmt.Printf("  %s\n", p.Url)
		fmt.Printf("  published: %s\n\n", p.PublishedAt.Format(time.RFC1123))
	}
	return nil
}
