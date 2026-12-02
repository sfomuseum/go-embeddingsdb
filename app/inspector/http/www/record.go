package www

import (
	"fmt"
	"html/template"
	"net/http"
	"slices"

	"github.com/aaronland/go-http/v5/sanitize"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/sfomuseum/go-embeddingsdb"
	inspector_http "github.com/sfomuseum/go-embeddingsdb/app/inspector/http"
	"github.com/sfomuseum/go-embeddingsdb/client"
	"github.com/sfomuseum/go-embeddingsdb/options"
)

// RecordHandlerOptions defines configuration options for RecordHandler.
type RecordHandlerOptions struct {
	// Client is the embeddingsdb client used to retrieve the record, models, providers and similar records.
	Client client.Client
	// Templates is the set of HTML templates; it must contain a "record" template.
	Templates *template.Template
	// MaxResults is the maximum number of similar records to retrieve and display.
	MaxResults int32
	// EnableSearch indicates whether links to the search form are shown in the rendered page.
	EnableSearch bool
	// URIs defines the URL paths used when building links in the rendered page.
	URIs *inspector_http.URIs
}

// RecordHandlerVars defines the variables passed to the "record" template.
type RecordHandlerVars struct {
	// Record is the record being displayed.
	Record *embeddingsdb.Record
	// Similar is the list of records similar to Record, with their distances.
	Similar []*embeddingsdb.SimilarRecord
	// Models is the list of models available for the similar records query.
	Models []string
	// Providers is the list of providers that the similar records may be restricted to.
	Providers []string
	// SimilarProvider is the provider the similar records are restricted to, or empty for any provider.
	SimilarProvider string
	// MaxDistance is the custom maximum distance applied to the similar records query, or 0 if none was set.
	MaxDistance float32
	// EnableSearch indicates whether links to the search form are shown.
	EnableSearch bool
	// URIs defines the URL paths used to build links in the template.
	URIs *inspector_http.URIs
}

// RecordHandler returns an http.Handler that renders the "record" template for the record identified
// by the request, along with records similar to it. The "similar-provider", "custom-max-distance" and
// "max-distance" query parameters refine the similar records query. It returns an error if the template is missing.
func RecordHandler(opts *RecordHandlerOptions) (http.Handler, error) {

	t := opts.Templates.Lookup("record")

	if t == nil {
		return nil, fmt.Errorf("Failed to load 'record' template")
	}

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		record, err := inspector_http.GetRecordFromRequest(req, opts.Client)

		if err != nil {
			logger.Error("Failed to get database record", "error", err)
			http.Error(rsp, "Not found", http.StatusNotFound)
			return
		}

		models_opts := []options.Option{
			options.NewProviderOption(record.Provider),
		}

		models, err := opts.Client.Models(ctx, models_opts...)

		if err != nil {
			logger.Error("Failed to retrieve models", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		providers_opts := []options.Option{
			options.NewModelOption(record.Model),
		}

		providers, err := opts.Client.Providers(ctx, providers_opts...)

		if err != nil {
			logger.Error("Failed to retrieve providers", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		model, err := sanitize.GetString(req, "model")

		if err != nil {
			logger.Error("Failed to derive model", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		if !slices.Contains(models, model) {
			logger.Error("Unsupported model parameter", "model", model, "models", models)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		similar_req := &embeddingsdb.SimilarRecordsRequest{
			Embeddings: record.Embeddings,
			Model:      model,
			Exclude: []string{
				record.DepictionId,
			},
		}

		custom_opts := make([]options.Option, 0)

		custom_opts = append(custom_opts, options.NewMaxResultsOption(opts.MaxResults))

		similar_provider, err := sanitize.GetString(req, "similar-provider")

		if err != nil {
			logger.Error("Failed to derive similar-provider parameter", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		if similar_provider != "" {

			if !slices.Contains(providers, similar_provider) {
				logger.Error("Unsupported similar-provider parameter", "provider", similar_provider)
				http.Error(rsp, "Bad request", http.StatusBadRequest)
				return
			}

			custom_opts = append(custom_opts, options.NewSimilarProviderOption(similar_provider))
		}

		max_dist := float32(0.0)

		custom_max_dist, err := sanitize.GetBool(req, "custom-max-distance")

		if err != nil {
			logger.Error("Failed to derive custom max distance from query", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		if custom_max_dist {

			max64, err := sanitize.GetFloat64(req, "max-distance")

			if err != nil {
				logger.Error("Failed to derive max distance from query", "error", err)
				http.Error(rsp, "Bad request", http.StatusBadRequest)
				return
			}

			max_dist = float32(max64)

			custom_opts = append(custom_opts, options.NewMaxDistanceOption(max_dist))
		}

		similar, err := opts.Client.SimilarRecords(ctx, similar_req, custom_opts...)

		if err != nil {
			logger.Error("Failed to retrieve similar records", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		vars := RecordHandlerVars{
			Record:          record,
			Similar:         similar,
			Models:          models,
			Providers:       providers,
			SimilarProvider: similar_provider,
			MaxDistance:     max_dist,
			EnableSearch:    opts.EnableSearch,
			URIs:            opts.URIs,
		}

		err = t.Execute(rsp, vars)

		if err != nil {
			logger.Error("Failed to render template", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		return
	}

	return http.HandlerFunc(fn), nil
}
