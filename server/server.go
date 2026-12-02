// Package server provides a registry of, and interface for, network servers that expose an embeddings database.
package server

import (
	"context"

	"github.com/aaronland/go-roster/v2"
)

// Server defines an interface for a network-based interface for interacting with an embeddings server.
type Server interface {
	// ListenAndServe starts a new server and listens for requests.
	ListenAndServe(context.Context) error
}

var registry = roster.NewRegistry[Server]()

// ServerInitializationFunc is a function used to create a Server from a URI.
type ServerInitializationFunc = roster.Factory[Server]

// MustRegisterServer is like RegisterServer but panics if registration fails.
func MustRegisterServer(ctx context.Context, scheme string, fn ServerInitializationFunc) {

	err := RegisterServer(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterServer registers 'fn' as the function used to create Server instances for 'scheme'.
func RegisterServer(ctx context.Context, scheme string, fn ServerInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewServer returns a new Server for 'uri', using the initialization function registered for its scheme.
func NewServer(ctx context.Context, uri string) (Server, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered server schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
