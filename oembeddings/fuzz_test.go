package oembeddings

import (
	"os"
	"testing"
)

// FuzzValidate checks that arbitrary bytes never cause Validate to panic.
func FuzzValidate(f *testing.F) {

	for _, path := range []string{
		"../fixtures/oembeddings_image.json",
		"../fixtures/oembeddings_text.json",
		"../fixtures/oembeddings_extra.json",
		"../fixtures/oembeddings_empty.json",
	} {

		body, err := os.ReadFile(path)

		if err != nil {
			f.Fatalf("Failed to read %s, %v", path, err)
		}

		f.Add(body)
	}

	f.Add([]byte("null"))
	f.Add([]byte("[]"))
	f.Add([]byte(`{"type":1}`))

	f.Fuzz(func(t *testing.T, body []byte) {
		_, _ = Validate(body)
	})
}

// FuzzFromAttributes checks that any attributes accepted by FromAttributes can be converted with
// AsMap and accepted again, yielding the same OEmbeddings value.
func FuzzFromAttributes(f *testing.F) {

	f.Add("image", "https://example.com/a.jpg", "https://example.com/d", "https://example.com/s", "Title", "Credit", "Provider", "https://example.com")
	f.Add("text", "hello", "", "https://example.com/s", "Title", "Credit", "Provider", "https://example.com")

	f.Fuzz(func(t *testing.T, typ, preview, depiction_url, subject_url, title, creditline, provider_name, provider_url string) {

		attrs := map[string]string{
			"type":               typ,
			"preview":            preview,
			"subject_url":        subject_url,
			"subject_title":      title,
			"subject_creditline": creditline,
			"provider_name":      provider_name,
			"provider_url":       provider_url,
		}

		if depiction_url != "" {
			attrs["depiction_url"] = depiction_url
		}

		oe, err := FromAttributes(attrs)

		if err != nil {
			return
		}

		oe2, err := FromAttributes(oe.AsMap())

		if err != nil {
			t.Fatalf("Failed to re-parse AsMap output for %+v, %v", oe, err)
		}

		if *oe != *oe2 {
			t.Fatalf("Round trip mismatch, got %+v, expected %+v", oe2, oe)
		}
	})
}
