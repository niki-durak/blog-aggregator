package main

import (
    "context"
    "fmt"
	"strconv"

    "github.com/niki-durak/blog-aggregator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
    limit := 2

	if len(cmd.args) > 0 {
		parsedLimit, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
		limit = parsedLimit
	}

    posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
        ID:    user.ID,
        Limit: int32(limit),
    })
    if err != nil {
        return err
    }

    for _, post := range posts {
        fmt.Println(post.Title)
        fmt.Println(post.Url)
        fmt.Println()
    }

    return nil
}