package http

import (
	"fmt"
	net_http "net/http"

	"github.com/aaronland/go-http/v5/sanitize"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/sfomuseum/go-embeddingsdb"
	"github.com/sfomuseum/go-embeddingsdb/client"
)

// GetRecordFromRequest retrieves the record identified by the "provider" and "depiction_id" path values
// and the "model" query parameter of req. It returns an error if any are missing or the record can not be retrieved.
func GetRecordFromRequest(req *net_http.Request, cl client.Client) (*embeddingsdb.Record, error) {

	ctx := req.Context()

	provider := req.PathValue("provider")
	logger := slog.LoggerWithRequest(req, nil)

	if provider == "" {
		return nil, fmt.Errorf("Missing or invalid provider")
	}

	depiction_id := req.PathValue("depiction_id")

	if depiction_id == "" {
		return nil, fmt.Errorf("Missing or invalid depiction ID")
	}

	model, err := sanitize.GetString(req, "model")

	if err != nil {
		return nil, fmt.Errorf("Failed to derive model, %w", err)
	}

	if model == "" {
		return nil, fmt.Errorf("Missing or invalid model")
	}

	logger.Debug("Fetch record", "provider", provider, "model", model, "depiction_id", depiction_id)

	record_req := &embeddingsdb.GetRecordRequest{
		Provider:    provider,
		Model:       model,
		DepictionId: depiction_id,
	}

	record, err := cl.GetRecord(ctx, record_req)

	if err != nil {
		return nil, fmt.Errorf("Failed to get record, %w", err)
	}

	return record, nil
}
