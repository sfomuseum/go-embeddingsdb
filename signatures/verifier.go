package signatures

import (
	"context"

	"github.com/aaronland/go-roster/v2"
)

// Verifier defines the interface for validating digital signatures against
// raw data payloads.
type Verifier interface {
	// Verify checks if the provided signature is valid for the given data.
	Verify(context.Context, []byte, []byte) (bool, error)
}

// verifier_registry maps URI schemes to Verifier initialization functions.
var verifier_registry = roster.NewRegistry[Verifier]()

// VerifierInitializationFunc is a function used to create a Verifier from a URI.
type VerifierInitializationFunc = roster.Factory[Verifier]

// MustRegisterVerifier is like RegisterVerifier but panics if registration fails.
func MustRegisterVerifier(ctx context.Context, scheme string, fn VerifierInitializationFunc) {

	err := RegisterVerifier(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterVerifier registers 'fn' as the function used to create Verifier instances for 'scheme'.
func RegisterVerifier(ctx context.Context, scheme string, fn VerifierInitializationFunc) error {
	return verifier_registry.Register(ctx, scheme, fn)
}

// NewVerifier returns a new Verifier for 'uri', using the initialization function registered for its scheme.
func NewVerifier(ctx context.Context, uri string) (Verifier, error) {
	return verifier_registry.New(ctx, uri)
}

// VerifierSchemes returns the list of registered verifier schemes.
func VerifierSchemes() []string {
	return verifier_registry.Schemes(context.Background())
}
