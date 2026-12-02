// Package html embeds and loads the HTML templates used by the inspector application.
package html

import (
	"context"
	"embed"
	"html/template"

	sfom_html "github.com/sfomuseum/go-template/html"
)

// FS contains the embedded HTML template files.
//
//go:embed *.html
var FS embed.FS

// LoadTemplates parses the embedded HTML templates in FS.
func LoadTemplates(ctx context.Context) (*template.Template, error) {
	return sfom_html.LoadTemplates(ctx, FS)
}
