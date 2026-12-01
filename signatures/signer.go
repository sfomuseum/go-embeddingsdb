package signatures

import (
	"context"

	"github.com/aaronland/go-roster/v2"
)

// Signer defines the interface for creating digital signatures.
type Signer interface {
	// Sign takes a byte slice and returns the resulting signature.
	Sign(context.Context, []byte) ([]byte, error)
	// Verifier returns a Verifier for the underlying credentials.
	Verifier(context.Context) (Verifier, error)
	// PublicKey returns the public representation of the signing key.
	PublicKey(context.Context) ([]byte, error)
}

// signer_registry maps URI schemes to Signer initialization functions.
var signer_registry = roster.NewRegistry[Signer]()

// SignerInitializationFunc is a function used to create a Signer from a URI.
type SignerInitializationFunc = roster.Factory[Signer]

// MustRegisterSigner is like RegisterSigner but panics if registration fails.
func MustRegisterSigner(ctx context.Context, scheme string, fn SignerInitializationFunc) {

	err := RegisterSigner(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterSigner registers 'fn' as the function used to create Signer instances for 'scheme'.
func RegisterSigner(ctx context.Context, scheme string, fn SignerInitializationFunc) error {
	return signer_registry.Register(ctx, scheme, fn)
}

// NewSigner returns a new Signer for 'uri', using the initialization function registered for its scheme.
func NewSigner(ctx context.Context, uri string) (Signer, error) {
	return signer_registry.New(ctx, uri)
}

// Schemes returns the list of registered signer schemes.
func Schemes() []string {
	return signer_registry.Schemes(context.Background())
}
