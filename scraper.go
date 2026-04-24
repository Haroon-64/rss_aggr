package main

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/Haroon-64/rss_aggr/internal/database"
	"github.com/google/uuid"
)

func startScrape(db *database.Queries, concurency int, timeBetween time.Duration) {
	log.Printf("scraping on %v, period %v", concurency, timeBetween)

	ticker := time.NewTicker(timeBetween)

	for ; ; <-ticker.C {
		feeds, err := db.GetNextFeedsToFetch(context.Background(), int32(concurency))
		if err != nil {
			log.Println("failed to fetch feeds", err)
			continue
		}
		wGroup := &sync.WaitGroup{}
		for _, feed := range feeds {
			wGroup.Add(1)
			go scrapeFeedWorker(db, wGroup, feed)
		}

		wGroup.Wait()
	}

}

func scrapeFeedWorker(db *database.Queries, wGroup *sync.WaitGroup, feed database.Feed) {
	defer wGroup.Done()

	log.Printf("scraping feed %v", feed.Url)
	_, err := db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		log.Println("failed to mark feed fetched", err)
		return
	}
	feedData, err := urlToFeed(feed.Url)
	if err != nil {
		log.Println("failed to fetch feed", err)
		return
	}
	for _, post := range feedData.Channel.Item {
		description := sql.NullString{}
		if post.Description != "" {
			description.String = post.Description
			description.Valid = true
		}
		t, err := time.Parse(time.RFC1123Z, post.PubDate)
		if err != nil {
			log.Println("failed to parse pubdate", err)
			continue
		}

		_, err = db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       post.Title,
			Description: description,
			PublishedAt: t,
			Url:         post.Link,
			FeedID:      feed.ID,
		})
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				continue
			}
			log.Println("failed to create post", err)
			continue
		}
	}
	log.Printf("finished scraping feed %v with %v items", feed.Url, len(feedData.Channel.Item))

}
