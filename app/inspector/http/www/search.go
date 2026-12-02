package www

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/aaronland/go-http/v5/slog"
	inspector_http "github.com/sfomuseum/go-embeddingsdb/app/inspector/http"
	"github.com/sfomuseum/go-embeddingsdb/client"
)

// SearchHandlerOptions defines configuration options for SearchHandler.
type SearchHandlerOptions struct {
	Client       client.Client
	Templates    *template.Template
	EnableSearch bool
	URIs         *inspector_http.URIs
}

// SearchHandlerFormVars defines the variables passed to the "search" template.
type SearchHandlerFormVars struct {
	Models       []string
	Providers    []string
	EnableSearch bool
	URIs         *inspector_http.URIs
}

// SearchHandler returns an http.Handler that renders the "search" template (the search form), populated
// with the available models and providers. It returns an error if the template is missing.
func SearchHandler(opts *SearchHandlerOptions) (http.Handler, error) {

	t := opts.Templates.Lookup("search")

	if t == nil {
		return nil, fmt.Errorf("Failed to load 'search_form' template")
	}

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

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

		vars := SearchHandlerFormVars{
			Models:       models,
			Providers:    providers,
			EnableSearch: opts.EnableSearch,
			URIs:         opts.URIs,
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
