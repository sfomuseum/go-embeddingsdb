// Package inspector implements a minimalist web-interface for inspecting documents stored in an embeddingsdb-server instance.
package inspector

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/aaronland/go-http/v5/response"
	"github.com/aaronland/go-http/v5/server"
	"github.com/sfomuseum/go-embeddings"
	inspector_http "github.com/sfomuseum/go-embeddingsdb/app/inspector/http"
	"github.com/sfomuseum/go-embeddingsdb/app/inspector/http/api"
	"github.com/sfomuseum/go-embeddingsdb/app/inspector/http/www"
	"github.com/sfomuseum/go-embeddingsdb/app/inspector/www/static"
	"github.com/sfomuseum/go-embeddingsdb/app/inspector/www/templates/html"
	"github.com/sfomuseum/go-embeddingsdb/client"
	"github.com/sfomuseum/go-flags/flagset"
)

// Run runs the inspector application using the flags defined by DefaultFlagSet.
func Run(ctx context.Context) error {
	fs := DefaultFlagSet()
	return RunWithFlagSet(ctx, fs)
}

// RunWithFlagSet runs the inspector application using fs. It parses fs (and INSPECTOR_-prefixed
// environment variables), connects to the EmbeddingsDB client, registers the HTML and API handlers
// (the search handlers only if -enable-search is set) and serves requests until the server stops or
// the process receives an interrupt or SIGTERM signal.
func RunWithFlagSet(ctx context.Context, fs *flag.FlagSet) error {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "INSPECTOR")

	if err != nil {
		return fmt.Errorf("Failed to derive flags from environment variables, %w", err)
	}

	if verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	logger := slog.Default()

	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cl, err := client.NewClient(ctx, client_uri)

	if err != nil {
		return fmt.Errorf("Failed to create new client, %w", err)
	}

	cl_closefunc := func() {

		ctx := context.Background()
		err := cl.Close(ctx)

		if err != nil {
			slog.Error("Failed to close", "error", err)
		}
	}

	defer cl_closefunc()

	t, err := html.LoadTemplates(ctx)

	if err != nil {
		return fmt.Errorf("Failed to load HTML templates, %w", err)
	}

	uris, err := inspector_http.DefaultURIs(uri_prefix)

	if err != nil {
		return fmt.Errorf("Failed to derive default URIs, %w", err)
	}

	mux := http.NewServeMux()

	// It is probably time to start using aaronland/go-http/route

	null_handler := response.NullHandler()
	mux.Handle("/favicon.ico", null_handler)
	mux.Handle("/sw.js", null_handler)

	static_handler := http.FileServerFS(static.FS)

	if uri_prefix != "" {
		static_handler = http.StripPrefix(uri_prefix, static_handler)
	}

	mux.Handle(uris.CSS, static_handler)
	mux.Handle(uris.JavaScript, static_handler)

	list_opts := &www.ListHandlerOptions{
		Client:       cl,
		Templates:    t,
		URIs:         uris,
		EnableSearch: enable_search,
	}

	list_handler, err := www.ListHandler(list_opts)

	if err != nil {
		return fmt.Errorf("Failed to create new list handler, %w", err)
	}

	logger.Debug("Register list handler", "uri", uris.List)
	mux.Handle(uris.List, list_handler)

	record_opts := &www.RecordHandlerOptions{
		Client:       cl,
		Templates:    t,
		MaxResults:   int32(max_results),
		EnableSearch: enable_search,
		URIs:         uris,
	}

	record_handler, err := www.RecordHandler(record_opts)

	if err != nil {
		return fmt.Errorf("Failed to create new record handler, %w", err)
	}

	logger.Debug("Register record handler", "uri", uris.RecordWithVars)
	mux.Handle(uris.RecordWithVars, record_handler)

	api_embeddings_opts := &api.EmbeddingsHandlerOptions{
		Client: cl,
	}

	api_embeddings_handler, err := api.EmbeddingsHandler(api_embeddings_opts)

	if err != nil {
		return fmt.Errorf("Failed to create new API embeddings handler, %w", err)
	}

	logger.Debug("Register API embeddings handler", "uri", uris.APIEmbeddingsWithVars)
	mux.Handle(uris.APIEmbeddingsWithVars, api_embeddings_handler)

	api_models_opts := &api.ModelsHandlerOptions{
		Client: cl,
	}

	api_models_handler, err := api.ModelsHandler(api_models_opts)

	if err != nil {
		return fmt.Errorf("Failed to create new API models handler, %w", err)
	}

	logger.Debug("Register API models handler", "uri", uris.APIModels)
	mux.Handle(uris.APIModels, api_models_handler)

	api_providers_opts := &api.ProvidersHandlerOptions{
		Client: cl,
	}

	api_providers_handler, err := api.ProvidersHandler(api_providers_opts)

	if err != nil {
		return fmt.Errorf("Failed to create new API providers handler, %w", err)
	}

	logger.Debug("Register API providers handler", "uri", uris.APIProviders)
	mux.Handle(uris.APIProviders, api_providers_handler)

	if enable_search {

		emb_cl, err := embeddings.NewEmbedder32(ctx, embeddings_client_uri)

		if err != nil {
			return fmt.Errorf("Failed to create new embeddings client, %w", err)
		}

		defer emb_cl.Close()

		search_opts := &www.SearchHandlerOptions{
			Client:       cl,
			Templates:    t,
			EnableSearch: enable_search,
			URIs:         uris,
		}

		search_handler, err := www.SearchHandler(search_opts)

		if err != nil {
			return fmt.Errorf("Failed to create search handler, %w", err)
		}

		logger.Debug("Register search handler", "uri", uris.Search)
		mux.Handle(uris.Search, search_handler)

		api_search_opts := &api.SearchHandlerOptions{
			Client:           cl,
			EmbeddingsClient: emb_cl,
			MaxResults:       int32(max_results),
			MaxUploadSize:    max_upload_size,
		}

		api_search_handler, err := api.SearchHandler(api_search_opts)

		if err != nil {
			return fmt.Errorf("Failed to create API search handler, %w", err)
		}

		logger.Debug("Register API search handler", "uri", uris.APISearch)
		mux.Handle(uris.APISearch, api_search_handler)
	}

	s, err := server.NewServer(ctx, server_uri)

	if err != nil {
		return fmt.Errorf("Failed to create new server, %w", err)
	}

	logger.Info("Listen for requests", "address", s.Address())

	err = s.ListenAndServe(ctx, mux)

	if err != nil {
		return fmt.Errorf("Failed to start server, %w", err)
	}

	return nil
}
