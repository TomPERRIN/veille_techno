package sources

import (
	"database/sql"
	"middleware/ingestor/internal/helpers"
	"middleware/ingestor/internal/models"

	"github.com/google/uuid"
)

func GetAllSources() ([]models.Source, error) {
	rows, err := helpers.DB.Query(`SELECT id, name, url, format, lang, enabled, poll_interval_s,
		start_poll_at, last_fetched_at, last_error FROM sources`)
	if err != nil {
		return nil, err
	}
	return scanAllSources(rows)
}

// GetSourceById
// Returns sql.ErrNoRows when there is no corresponding source.
func GetSourceById(id *uuid.UUID) (*models.Source, error) {
	rows, err := helpers.DB.Query(`SELECT id, name, url, format, lang, enabled, poll_interval_s,
		start_poll_at, last_fetched_at, last_error FROM sources WHERE id = ?`, id.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, sql.ErrNoRows
	}
	source, err := scanSource(rows)
	if err != nil {
		return nil, err
	}

	return &source, nil
}

func InsertSource(source models.Source) error {
	_, err := helpers.DB.Exec(`INSERT INTO sources (id, name, url, format, lang, enabled,
		poll_interval_s, start_poll_at, last_fetched_at, last_error)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		source.Id, source.Name, source.Url, source.Format, source.Lang, source.Enabled,
		source.PollIntervalS, source.StartPollAt, source.LastFetchedAt, source.LastError)
	return err
}

// UpdateSource
// Replaces the fields a client can set. last_fetched_at and last_error are
// filled by the poller, not by the client: they are left untouched here.
func UpdateSource(source models.Source) error {
	_, err := helpers.DB.Exec(`UPDATE sources SET name = ?, url = ?, format = ?, lang = ?,
		enabled = ?, poll_interval_s = ?, start_poll_at = ?
		WHERE id = ?`,
		source.Name, source.Url, source.Format, source.Lang, source.Enabled,
		source.PollIntervalS, source.StartPollAt, source.Id)
	return err
}

// DeleteSource
// Deletes the source, and the articles ingested from it. SQLite does not
// reliably enforce its foreign keys with the Go driver (cf. TP), so the
// cascade is done here, in one transaction.
func DeleteSource(id *uuid.UUID) error {
	transaction, err := helpers.DB.Begin()
	if err != nil {
		return err
	}
	// Rollback does nothing when the transaction has been committed
	defer transaction.Rollback()

	_, err = transaction.Exec("DELETE FROM articles WHERE source_id = ?", id.String())
	if err != nil {
		return err
	}

	_, err = transaction.Exec("DELETE FROM sources WHERE id = ?", id.String())
	if err != nil {
		return err
	}

	return transaction.Commit()
}

// scanAllSources
// Reads every row, then closes them
func scanAllSources(rows *sql.Rows) ([]models.Source, error) {
	defer rows.Close()

	sources := []models.Source{}
	for rows.Next() {
		source, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}
	return sources, rows.Err()
}

// scanSource
// Reads the current row into a Source.
func scanSource(rows *sql.Rows) (models.Source, error) {
	var source models.Source
	err := rows.Scan(&source.Id, &source.Name, &source.Url, &source.Format, &source.Lang,
		&source.Enabled, &source.PollIntervalS, &source.StartPollAt, &source.LastFetchedAt, &source.LastError)
	return source, err
}
