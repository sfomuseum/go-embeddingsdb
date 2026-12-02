// Package api implements the JSON API handlers for the inspector application.
package api

import (
	"bytes"
	"encoding/json/v2"
	"image"
	"io"
	"net/http"
	"slices"
	"strings"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/aaronland/go-http/v5/sanitize"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/sfomuseum/go-embeddings"
	"github.com/sfomuseum/go-embeddingsdb"
	"github.com/sfomuseum/go-embeddingsdb/client"
	"github.com/sfomuseum/go-embeddingsdb/options"
)

// SearchHandlerOptions defines configuration options for SearchHandler.
type SearchHandlerOptions struct {
	// Client is the embeddingsdb client used to list models and query for similar records.
	Client client.Client
	// EmbeddingsClient is the embedder used to generate text or image embeddings for the search query.
	EmbeddingsClient embeddings.Embedder[float32]
	// MaxUploadSize is the maximum size, in bytes, of a request body (including image uploads) that will be accepted.
	MaxUploadSize int64
	// MaxResults is the maximum number of similar records to return for a search.
	MaxResults int32
}

// SearchHandler returns an http.Handler, which only accepts POST requests, that generates embeddings
// from either a text "query" or an image "upload" (as determined by the "search-by" form value; uploads
// are limited to MaxUploadSize bytes), using the given "model", and writes the JSON-encoded list of
// similar records. The "custom-max-distance", "max-distance" and "similar-provider" form values may be used to refine results.
func SearchHandler(opts *SearchHandlerOptions) (http.Handler, error) {

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		if req.Method != http.MethodPost {
			http.Error(rsp, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		models, err := opts.Client.Models(ctx)

		if err != nil {
			logger.Error("Failed to retrieve models", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		providers, err := opts.Client.Providers(ctx)

		if err != nil {
			logger.Error("Failed to retrieve providers", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Process form parameters

		req.Body = http.MaxBytesReader(rsp, req.Body, opts.MaxUploadSize)

		err = req.ParseMultipartForm(opts.MaxUploadSize)

		if err != nil {
			logger.Error("Failed to parse form", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		model, err := sanitize.PostString(req, "model")

		if err != nil {
			logger.Error("Failed to derive model from query", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		if !slices.Contains(models, model) {
			logger.Error("Unsupported model parameter", "model", model, "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		search_by, err := sanitize.PostString(req, "search-by")

		if err != nil {
			logger.Error("Failed to derive searby_by from query", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		logger.Debug("Process search", "search by", search_by, "model", model)

		var similar_embeddings []float32

		// To do: "fused" embeddings

		switch search_by {
		case "query":

			q, err := sanitize.PostString(req, "query")

			if err != nil {
				logger.Error("Failed to derive search from query", "error", err)
				http.Error(rsp, "Bad request", http.StatusBadRequest)
				return
			}

			// Hack...
			emb_model := strings.Replace(model, "apple/mobileclip_", "", 1)

			logger.Debug("Generate embeddings", "model", emb_model, "query", q)

			emb_req := &embeddings.EmbeddingsRequest{
				Body:  []byte(q),
				Model: emb_model,
			}

			emb_rsp, err := opts.EmbeddingsClient.TextEmbeddings(ctx, emb_req)

			if err != nil {
				logger.Error("Failed to derive embeddings for search", "error", err)
				http.Error(rsp, "Internal server error", http.StatusInternalServerError)
				return
			}

			similar_embeddings = emb_rsp.Embeddings()

		case "upload":

			r, _, err := req.FormFile("upload")

			if err != nil {
				logger.Error("Failed to read upload", "error", err)
				http.Error(rsp, "Bad request", http.StatusBadRequest)
				return
			}

			defer r.Close()

			im_body, err := io.ReadAll(r)

			if err != nil {
				logger.Error("Failed to read upload body", "error", err)
				http.Error(rsp, "Internal server error", http.StatusInternalServerError)
				return
			}

			logger.Debug("Handle image body", "length", len(im_body))

			// Make sure this is an image

			im_r := bytes.NewReader(im_body)

			_, _, err = image.Decode(im_r)

			if err != nil {
				logger.Error("Failed to parse upload as image", "error", err)
				http.Error(rsp, "Internal server error", http.StatusUnsupportedMediaType)
				return
			}

			// Generate embeddings for image body

			// Hack...
			emb_model := strings.Replace(model, "apple/mobileclip_", "", 1)

			logger.Debug("Generate embeddings", "model", emb_model, "body", len(im_body))

			emb_req := &embeddings.EmbeddingsRequest{
				Body:  im_body,
				Model: emb_model,
			}

			emb_rsp, err := opts.EmbeddingsClient.ImageEmbeddings(ctx, emb_req)

			if err != nil {
				logger.Error("Failed to derive embeddings for upload", "error", err)
				http.Error(rsp, "Internal server error", http.StatusInternalServerError)
				return
			}

			similar_embeddings = emb_rsp.Embeddings()

		default:
			logger.Error("Unsupported search by type")
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return

		}

		//

		similar_req := &embeddingsdb.SimilarRecordsRequest{
			Embeddings: similar_embeddings,
			Model:      model,
		}

		custom_opts := make([]options.Option, 0)

		custom_opts = append(custom_opts, options.NewMaxResultsOption(opts.MaxResults))

		custom_max_dist, err := sanitize.PostBool(req, "custom-max-distance")

		if err != nil {
			logger.Error("Failed to derive custom max distance from query", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		if custom_max_dist {

			max_dist, err := sanitize.PostFloat64(req, "max-distance")

			if err != nil {
				logger.Error("Failed to derive max distance from query", "error", err)
				http.Error(rsp, "Bad request", http.StatusBadRequest)
				return
			}

			max32 := float32(max_dist)
			custom_opts = append(custom_opts, options.NewMaxDistanceOption(max32))
		}

		similar_provider, err := sanitize.PostString(req, "similar-provider")

		if err != nil {
			logger.Error("Failed to derive similar-provider parameter", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		if similar_provider != "" {

			if !slices.Contains(providers, similar_provider) {
				logger.Error("Unsupported similar-provider parameter", "provider", similar_provider, "error", err)
				http.Error(rsp, "Bad request", http.StatusBadRequest)
				return
			}

			// DEPRECATED
			// similar_req.SimilarProvider = &similar_provider

			custom_opts = append(custom_opts, options.NewSimilarProviderOption(similar_provider))
		}

		logger.Debug("Find similar records", "model", model, "similar provider", similar_provider, "embeddings", len(similar_embeddings))

		similar, err := opts.Client.SimilarRecords(ctx, similar_req, custom_opts...)

		if err != nil {
			logger.Error("Failed to retrieve similar records", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		logger.Debug("Similar results", "count", len(similar))

		rsp.Header().Set("Content-type", "application/json")

		err = json.MarshalWrite(rsp, similar)

		if err != nil {
			logger.Error("Failed to encode similar records", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		return
	}

	return http.HandlerFunc(fn), nil
}
