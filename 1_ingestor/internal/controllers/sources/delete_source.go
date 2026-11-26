package sources

import (
	"middleware/ingestor/internal/helpers"
	"middleware/ingestor/internal/services/sources"
	"net/http"

	"github.com/google/uuid"
)

// DeleteSource
// @Tags         sources
// @Summary      Delete a source.
// @Description  Removes the feed, and the articles ingested from it with it.
// @Param        id             path      string  true  "Source id (uuid)"
// @Success      204            {object}  nil
// @Failure      404            {object}  models.Problem  "Source not found"
// @Failure      500            {object}  models.Problem  "Something went wrong"
// @Router       /sources/{id} [delete]
func DeleteSource(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sourceId, _ := ctx.Value("sourceId").(uuid.UUID) // getting key set in context.go

	err := sources.DeleteSource(&sourceId)
	if err != nil {
		helpers.RespondError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
