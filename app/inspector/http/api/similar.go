package api

import (
	"encoding/json/v2"
	"net/http"

	"github.com/aaronland/go-http/v5/slog"
	inspector_http "github.com/sfomuseum/go-embeddingsdb/app/inspector/http"
	"github.com/sfomuseum/go-embeddingsdb/client"
)

// SimilarHandlerOptions defines configuration options for SimilarHandler.
type SimilarHandlerOptions struct {
	// Client is the embeddingsdb client used to query for records similar to the requested record.
	Client client.Client
}

// SimilarHandler returns an http.Handler that writes the JSON-encoded list of records similar to the
// record identified by the request (see inspector/http.GetSimilarRecordsFromRequest).
func SimilarHandler(opts *SimilarHandlerOptions) (http.Handler, error) {

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		logger := slog.LoggerWithRequest(req, nil)

		similar, err := inspector_http.GetSimilarRecordsFromRequest(req, opts.Client)

		if err != nil {
			logger.Error("Failed to get similar records", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		rsp.Header().Set("Content-type", "application/json")

		err = json.MarshalWrite(rsp, similar)

		if err != nil {
			logger.Error("Failed to encode results", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		return
	}

	return http.HandlerFunc(fn), nil
}
