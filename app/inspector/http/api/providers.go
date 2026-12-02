package api

import (
	"encoding/json/v2"
	"net/http"

	"github.com/aaronland/go-http/v5/sanitize"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/sfomuseum/go-embeddingsdb/client"
	"github.com/sfomuseum/go-embeddingsdb/options"
)

// ProvidersHandlerOptions defines configuration options for ProvidersHandler.
type ProvidersHandlerOptions struct {
	// Client is the embeddingsdb client used to list the providers in the database.
	Client client.Client
}

// ProvidersHandler returns an http.Handler that writes the JSON-encoded list of providers, optionally
// limited by the "model" query parameter.
func ProvidersHandler(opts *ProvidersHandlerOptions) (http.Handler, error) {

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		custom_opts := make([]options.Option, 0)

		model, err := sanitize.GetString(req, "model")

		if err != nil {
			logger.Error("Failed to derive model parameter", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		if model != "" {
			custom_opts = append(custom_opts, options.NewModelOption(model))
		}

		providers, err := opts.Client.Providers(ctx, custom_opts...)

		if err != nil {
			logger.Error("Failed to retrieve providers", "model", model, "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		rsp.Header().Set("Content-type", "application/json")

		err = json.MarshalWrite(rsp, providers)

		if err != nil {
			logger.Error("Failed to encode providers", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		return
	}

	return http.HandlerFunc(fn), nil
}
