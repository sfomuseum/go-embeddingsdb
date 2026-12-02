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
	// Client is the embeddingsdb client used to list the models and providers shown in the search form.
	Client client.Client
	// Templates is the set of HTML templates; it must contain a "search" template.
	Templates *template.Template
	// EnableSearch indicates whether links to the search form are shown in the rendered page.
	EnableSearch bool
	// URIs defines the URL paths used when building links and API calls in the rendered page.
	URIs *inspector_http.URIs
}

// SearchHandlerFormVars defines the variables passed to the "search" template.
type SearchHandlerFormVars struct {
	// Models is the list of models offered in the search form.
	Models []string
	// Providers is the list of providers the search may be restricted to.
	Providers []string
	// EnableSearch indicates whether links to the search form are shown.
	EnableSearch bool
	// URIs defines the URL paths used to build links and the search API endpoint in the template.
	URIs *inspector_http.URIs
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
