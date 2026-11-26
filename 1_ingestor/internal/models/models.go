package models

import (
	"time"

	"github.com/google/uuid"
)

type Source struct {
	Id *uuid.UUID `json:"id"`
	// fields a client can set
	Name          string     `json:"name"`
	Url           string     `json:"url"`
	Format        string     `json:"format" example:"rss"`
	Lang          string     `json:"lang" example:"fr"`
	Enabled       *bool      `json:"enabled" example:"true"`
	PollIntervalS int        `json:"poll_interval_s" example:"3600"`
	StartPollAt   *time.Time `json:"start_poll_at" format:"date-time" example:"2026-09-12T00:00:00Z"`
	// fields managed by the ingestor itself (the poller), never set by a client
	LastFetchedAt *time.Time `json:"last_fetched_at" format:"date-time" example:"2026-09-27T13:51:20.180Z"`
	LastError     *string    `json:"last_error" example:"connection refused"`
}

type IngestedArticle struct {
	Id           uuid.UUID `json:"id"`
	Url          string    `json:"url"`
	CanonicalUrl string    `json:"canonical_url"`
	SourceId     string    `json:"source_id"`
	FirstSeenAt  time.Time `json:"first_seen_at" format:"date-time" example:"2026-09-13T15:07:02Z"`
}
