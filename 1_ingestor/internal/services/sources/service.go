package sources

import (
	"database/sql"
	"errors"
	"fmt"
	"middleware/ingestor/internal/models"
	repository "middleware/ingestor/internal/repositories/sources"
	"strings"

	"github.com/google/uuid"
)

func GetAllSources() ([]models.Source, error) {
	sources, err := repository.GetAllSources()
	if err != nil {
		return nil, fmt.Errorf("retrieving sources: %w", err)
	}
	return sources, nil
}

func GetSourceById(id *uuid.UUID) (*models.Source, error) {
	source, err := repository.GetSourceById(id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("source %s: %w", id, models.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("retrieving source %s: %w", id, err)
	}
	return source, nil
}

func CreateSource(source models.Source) (*models.Source, error) {
	err := validateSource(source)
	if err != nil {
		return nil, err
	}
	applyDefaults(&source)

	// It's possible to check whether the source already exists
	/*_, err = GetSourceByUrl(source.Url)
	if err == nil {
		return nil, fmt.Errorf("source %s already exists: %w", source.Id, models.ErrConflict)
	}
	if !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}*/

	newId := uuid.New()
	source.Id = &newId
	err = repository.InsertSource(source)
	if err != nil {
		return nil, fmt.Errorf("creating source %s: %w", source.Id, err)
	}
	return GetSourceById(source.Id)
}

// UpdateSource
// Replaces the fields of an existing source. Returns ErrNotFound when there is
// no source with this id.
func UpdateSource(id *uuid.UUID, source models.Source) (*models.Source, error) {
	// PUT on an unknown id is a 404, not a create
	if _, err := GetSourceById(id); err != nil {
		return nil, err
	}

	err := validateSource(source)
	if err != nil {
		return nil, err
	}
	applyDefaults(&source)

	// last_fetched_at and last_error are filled by the poller, not by the client:
	// the repository update does not touch them.
	source.Id = id
	err = repository.UpdateSource(source)
	if err != nil {
		return nil, fmt.Errorf("updating source %s: %w", id, err)
	}
	return GetSourceById(id)
}

// DeleteSource
// Removes the source, and the articles ingested from it.
// Returns ErrNotFound when there is no source with this id.
func DeleteSource(id *uuid.UUID) error {
	if _, err := GetSourceById(id); err != nil {
		return err
	}

	err := repository.DeleteSource(id)
	if err != nil {
		return fmt.Errorf("deleting source %s: %w", id, err)
	}
	return nil
}

// applyDefaults
// Fills the optional fields a client may have left out, so that a source in
// the database always has a complete poller configuration.
func applyDefaults(source *models.Source) {
	if strings.TrimSpace(source.Format) == "" {
		source.Format = "rss"
	}
	if strings.TrimSpace(source.Lang) == "" {
		source.Lang = "unknown"
	}
	// a source is meant to be polled : enabled unless explicitly false
	if source.Enabled == nil {
		enabled := true
		source.Enabled = &enabled
	}
	if source.PollIntervalS == 0 {
		source.PollIntervalS = minimumPollIntervalS
	}
}
