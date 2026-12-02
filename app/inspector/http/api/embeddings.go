package api

import (
	"encoding/json/v2"
	"net/http"

	"github.com/aaronland/go-http/v5/slog"
	inspector_http "github.com/sfomuseum/go-embeddingsdb/app/inspector/http"
	"github.com/sfomuseum/go-embeddingsdb/client"
)

// EmbeddingsHandlerOptions defines configuration options for EmbeddingsHandler.
type EmbeddingsHandlerOptions struct {
	// Client is the embeddingsdb client used to retrieve the record whose embeddings are written.
	Client client.Client
}

// EmbeddingsHandler returns an http.Handler that writes the JSON-encoded embeddings of the record
// identified by the request (see inspector/http.GetRecordFromRequest). It responds with a 404 if the record can not be retrieved.
func EmbeddingsHandler(opts *EmbeddingsHandlerOptions) (http.Handler, error) {

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		logger := slog.LoggerWithRequest(req, nil)

		record, err := inspector_http.GetRecordFromRequest(req, opts.Client)

		if err != nil {
			logger.Error("Failed to get database record", "error", err)
			http.Error(rsp, "Not found", http.StatusNotFound)
			return
		}

		rsp.Header().Set("Content-type", "application/json")

		err = json.MarshalWrite(rsp, record.Embeddings)

		if err != nil {
			logger.Error("Failed to encode record", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		return
	}

	return http.HandlerFunc(fn), nil
}
