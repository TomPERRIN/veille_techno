package sources

import (
	"fmt"
	"middleware/ingestor/internal/models"
	"net/url"
	"strings"
)

// Polling a feed more often than every 5 minutes might get you blocked.
const minimumPollIntervalS = 300

// validateSource
// Checks every field a client sends
func validateSource(source models.Source) error {
	if strings.TrimSpace(source.Name) == "" {
		return fmt.Errorf("name must not be empty: %w", models.ErrUnprocessableEntity)
	}

	_, err := url.ParseRequestURI(source.Url)
	if err != nil {
		return fmt.Errorf("url %q invalid: %w", source.Url, models.ErrUnprocessableEntity)
	}

	// poll_interval_s : a value under the global minimum is refused, polling
	// too often gets the feed blocked. A value of 0 (left out) gets a default
	// in the service, see applyDefaults.
	if source.PollIntervalS < 0 {
		return fmt.Errorf("poll_interval_s %d is negative: %w", source.PollIntervalS, models.ErrUnprocessableEntity)
	}
	if source.PollIntervalS > 0 && source.PollIntervalS < minimumPollIntervalS {
		return fmt.Errorf("poll_interval_s %d is under the global minimum of %d: %w",
			source.PollIntervalS, minimumPollIntervalS, models.ErrUnprocessableEntity)
	}

	return nil
}
