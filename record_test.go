package embeddingsdb

import (
	"bytes"
	v1 "encoding/json"
	"fmt"
	"testing"
)

func testRecords() map[string]*Record {

	attrs := make(map[string]string)

	for i := 0; i < 30; i++ {
		attrs[fmt.Sprintf("k%02d", i)] = "Tom & <Jerry> \u2028 \"x\" \xff é"
	}

	return map[string]*Record{
		"empty":      {},
		"nil":        {Provider: "p", Model: "m", DepictionId: "d"},
		"populated":  {Provider: "p", Model: "m", DepictionId: "d", SubjectId: "s", Created: 1700000000, Embeddings: []float32{0.1, -2.5, 1e-7, 3e21, 1}, Attributes: attrs},
		"empty-vals": {Provider: "p", Embeddings: []float32{}, Attributes: map[string]string{}},
	}
}

// The canonical encoding must match the bytes produced by encoding/json (v1)
// since existing record signatures were derived from them.
func TestRecordMarshalCanonicalMatchesV1(t *testing.T) {

	for name, r := range testRecords() {

		t.Run(name, func(t *testing.T) {

			want, err := v1.Marshal(r)

			if err != nil {
				t.Fatalf("v1 marshal failed, %v", err)
			}

			got, err := r.MarshalCanonical()

			if err != nil {
				t.Fatalf("Failed to marshal, %v", err)
			}

			if !bytes.Equal(got, want) {
				t.Fatalf("Canonical encoding differs from encoding/json.\nGot:  %s\nWant: %s", got, want)
			}
		})
	}
}

// Hashes must not vary between invocations (map iteration order is random).
func TestRecordHashIsStable(t *testing.T) {

	for name, r := range testRecords() {

		t.Run(name, func(t *testing.T) {

			first, err := r.Hash()

			if err != nil {
				t.Fatalf("Failed to hash, %v", err)
			}

			for i := 0; i < 50; i++ {

				h, err := r.Hash()

				if err != nil {
					t.Fatalf("Failed to hash, %v", err)
				}

				if h != first {
					t.Fatalf("Hash is not stable, %s vs %s", h, first)
				}
			}
		})
	}
}

// Records with different content must produce different hashes.
func TestRecordHashDiffers(t *testing.T) {

	a := &Record{Provider: "p", Attributes: map[string]string{"a": "1"}}
	b := &Record{Provider: "p", Attributes: map[string]string{"a": "2"}}

	ha, err := a.Hash()

	if err != nil {
		t.Fatal(err)
	}

	hb, err := b.Hash()

	if err != nil {
		t.Fatal(err)
	}

	if ha == hb {
		t.Fatal("Expected different hashes for different records")
	}
}
