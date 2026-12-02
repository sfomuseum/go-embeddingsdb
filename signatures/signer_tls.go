package signatures

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/url"

	"github.com/sfomuseum/go-embeddingsdb/signatures/tls"
)

// TLSSigner knows how to sign data with the private key that
// belongs to a TLS (X.509) certificate.
type TLSSigner struct {
	Signer
	cert *x509.Certificate
	key  crypto.PrivateKey
}

func init() {

	err := RegisterSigner(context.Background(), "tls", NewTLSSigner)

	if err != nil {
		panic(err)
	}
}

// NewTLSSigner creates a new Signer using a TLS (X.509) certificate and private key defined by 'uri' which is expected to take the form of:
//
//	tls://?certificate-uri={CERTIFICATE_URI}&key-uri={KEY_URI}
//
// Both URIs are resolved using the functions in the [tls] package (gocloud.dev/runtimevar URIs holding PEM-encoded data).
func NewTLSSigner(ctx context.Context, uri string) (Signer, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	q := u.Query()

	cert_uri := q.Get("certificate-uri")
	key_uri := q.Get("key-uri")

	cert, err := tls.LoadCertFromURI(ctx, cert_uri)

	if err != nil {
		return nil, err
	}

	key, err := tls.LoadKeyFromURI(ctx, key_uri)

	if err != nil {
		return nil, err
	}

	s := &TLSSigner{
		cert: cert,
		key:  key,
	}

	return s, nil
}

// NewTLSSignerFromPEM loads a cert and its key from two PEM buffers.
func NewTLSSignerFromPEM(ctx context.Context, cert_pem []byte, key_pem []byte) (Signer, error) {

	cert, err := tls.LoadCertFromPEM(ctx, cert_pem)

	if err != nil {
		return nil, err
	}

	key, err := tls.LoadKeyFromPEM(ctx, key_pem)

	if err != nil {
		return nil, err
	}

	s := &TLSSigner{
		cert: cert,
		key:  key,
	}

	return s, nil
}

// Verifier returns a [TLSVerifier] for the signer's certificate.
func (s *TLSSigner) Verifier(ctx context.Context) (Verifier, error) {
	return NewTLSVerifierWithCertificate(ctx, s.cert)
}

// PublicKey returns the PEM-encoded X.509 certificate as the public key representation.
func (s *TLSSigner) PublicKey(ctx context.Context) ([]byte, error) {

	block := &pem.Block{
		Type:  tls.CERTIFICATE,
		Bytes: s.cert.Raw,
	}

	return pem.EncodeToMemory(block), nil
}

// Sign produces a detached signature of the supplied data, encoded using [tls.EncodeSignature].
// The signature algorithm is inferred from the key type (RSA PKCS#1 v1.5 or ECDSA over the SHA-256 hash of the data, or Ed25519 over the data itself).
func (s *TLSSigner) Sign(ctx context.Context, data []byte) ([]byte, error) {

	hash := sha256.Sum256(data)

	var sig []byte
	var err error

	switch k := s.key.(type) {
	case *rsa.PrivateKey:
		sig, err = rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, hash[:])
	case *ecdsa.PrivateKey:
		sig, err = ecdsa.SignASN1(rand.Reader, k, hash[:])
	case ed25519.PrivateKey:
		sig, err = ed25519.Sign(k, data), nil
	default:
		return nil, fmt.Errorf("Unsupported private key type")
	}

	if err != nil {
		return nil, err
	}

	return tls.EncodeSignature(sig), nil
}
