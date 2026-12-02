package main

import (
	"context"
	"fmt"
	"time"

	"database/sql"
	"github.com/lib/pq"
	"github.com/google/uuid"
	"github.com/niki-durak/blog-aggregator/internal/database"
)

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	_, err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		return err
	}
	rss, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}
	for _, post := range rss.Channel.Item {
		publishedAt, err := time.Parse(time.RFC1123Z, post.PubDate)
		if err != nil{
			fmt.Println(err)
		}
		publishedAtNull := sql.NullTime{
			Time:  publishedAt,
			Valid: err == nil,
		}
		description := sql.NullString{
			String: post.Description,
			Valid:  post.Description != "",
		}

		params := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       post.Title,
			Url:         post.Link,
			Description: description,
			PublishedAt: publishedAtNull,
			FeedID:      feed.ID,
		}
		_, err = s.db.CreatePost(context.Background(), params)
		if err != nil {
			if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
				continue
			}
			fmt.Println(err)
		}
	}
	return nil
}
