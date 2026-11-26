package sources

import (
	"encoding/json"
	"fmt"
	"middleware/ingestor/internal/helpers"
	"middleware/ingestor/internal/models"
	"middleware/ingestor/internal/services/sources"
	"net/http"

	"github.com/google/uuid"
)

// PutSource
// @Tags         sources
// @Summary      Update a source.
// @Description  Replace the fields of an existing feed. last_fetched_at and last_error are
// @Description  filled by the ingestor itself: they cannot be set here.
// @Accept       json
// @Produce      json
// @Param        id             path      string        true  "Source id (uuid)"
// @Param        source         body      models.Source true  "The source"
// @Success      200            {object}  models.Source
// @Failure      400            {object}  models.Problem  "Body is not valid JSON"
// @Failure      404            {object}  models.Problem  "Source not found"
// @Failure      422            {object}  models.Problem  "A field is invalid"
// @Failure      500            {object}  models.Problem  "Something went wrong"
// @Router       /sources/{id} [put]
func PutSource(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sourceId, _ := ctx.Value("sourceId").(uuid.UUID) // getting key set in context.go

	var source models.Source
	err := json.NewDecoder(r.Body).Decode(&source)
	if err != nil {
		helpers.RespondError(w, fmt.Errorf("body is not a valid source JSON object (%s): %w", err.Error(), models.ErrBadRequest))
		return
	}

	updatedSource, err := sources.UpdateSource(&sourceId, source)
	if err != nil {
		helpers.RespondError(w, err)
		return
	}

	helpers.RespondJSON(w, http.StatusOK, updatedSource)
}
