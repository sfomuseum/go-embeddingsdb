// Package http provides helpers shared by the inspector application's HTTP handlers.
package http

import (
	"net/url"
	"strings"
)

// URIs defines the URL paths used by the inspector application's handlers and templates.
// Fields suffixed "WithVars" contain {provider} and {depiction_id} wildcards for use with http.ServeMux.
type URIs struct {
	// CSS is the path from which the inspector's CSS assets are served.
	CSS string
	// JavaScript is the path from which the inspector's JavaScript assets are served.
	JavaScript string
	// List is the path of the paginated list of records (the application's index page).
	List string
	// Record is the base path for record detail pages, used to build links to individual records.
	Record string
	// RecordWithVars is the record detail page path with {provider} and {depiction_id} ServeMux wildcards.
	RecordWithVars string
	// Search is the path of the search form page.
	Search string
	// APIEmbeddings is the base path for the API endpoint returning a record's embeddings.
	APIEmbeddings string
	// APIEmbeddingsWithVars is the embeddings API path with {provider} and {depiction_id} ServeMux wildcards.
	APIEmbeddingsWithVars string
	// APISearch is the path of the API endpoint that performs searches by text or image.
	APISearch string
	// APIModels is the path of the API endpoint listing models.
	APIModels string
	// APIProviders is the path of the API endpoint listing providers.
	APIProviders string
}

// DefaultURIs returns a URIs instance with the default paths, each prepended with prefix (if not empty).
// The prefix is normalized to have a single leading slash and no trailing slash.
func DefaultURIs(prefix string) (*URIs, error) {

	u := &URIs{
		CSS:                   "/css/",
		JavaScript:            "/javascript/",
		List:                  "/",
		RecordWithVars:        "/record/{provider}/{depiction_id}/",
		Record:                "/record/",
		Search:                "/search/",
		APIEmbeddings:         "/api/embeddings/",
		APIEmbeddingsWithVars: "/api/embeddings/{provider}/{depiction_id}/",
		APISearch:             "/api/search/",
		APIModels:             "/api/models/",
		APIProviders:          "/api/providers/",
	}

	if prefix != "" {

		// The following hoop-jumping is necessary because
		// url.JoinPath will happily (and correctly) escape the
		// {foo} wilcard variables in URIs...

		prefix = strings.TrimLeft(prefix, "/")
		prefix, err := url.JoinPath("/", prefix)

		if err != nil {
			return nil, err
		}

		prefix = strings.TrimRight(prefix, "/")

		fields := []*string{
			&u.CSS,
			&u.JavaScript,
			&u.List,
			&u.Record,
			&u.RecordWithVars,
			&u.Search,
			&u.APIEmbeddings,
			&u.APIEmbeddingsWithVars,
			&u.APISearch,
			&u.APIModels,
			&u.APIProviders,
		}

		for _, ptr := range fields {
			*ptr = prefix + *ptr
		}
	}

	return u, nil
}
