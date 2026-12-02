package database

import (
	"testing"
)

func TestParseCursorStateRoundTrip(t *testing.T) {

	in := MultiDatabaseCursorState{
		DatabaseIndex: 2,
		Page:          7,
		Cursor:        "abc",
		Direction:     DirectionPrevious,
	}

	out, err := ParseCursorState(in.String())

	if err != nil {
		t.Fatalf("Failed to parse cursor, %v", err)
	}

	if out != in {
		t.Fatalf("Round trip mismatch, got %+v, expected %+v", out, in)
	}
}

func TestParseCursorStateRejectsNegativeValues(t *testing.T) {

	tests := []MultiDatabaseCursorState{
		{DatabaseIndex: -1, Page: 1, Direction: DirectionNext},
		{DatabaseIndex: 0, Page: -1, Direction: DirectionNext},
	}

	for _, in := range tests {

		_, err := ParseCursorState(in.String())

		if err == nil {
			t.Fatalf("Expected error parsing %+v", in)
		}
	}
}

// FuzzParseCursorState checks that arbitrary (client supplied) cursor strings never cause a panic
// and that any state which is accepted is safe to use as an index and page number by MultiDatabase.ListRecords.
func FuzzParseCursorState(f *testing.F) {

	f.Add("")
	f.Add("e30=")
	f.Add(MultiDatabaseCursorState{DatabaseIndex: 1, Page: 2, Cursor: "x", Direction: DirectionNext}.String())
	f.Add(MultiDatabaseCursorState{DatabaseIndex: -5}.String())
	f.Add("not base64!")

	f.Fuzz(func(t *testing.T, s string) {

		state, err := ParseCursorState(s)

		if err != nil {
			return
		}

		if state.DatabaseIndex < 0 || state.Page < 0 {
			t.Fatalf("Accepted unsafe cursor state %+v from %q", state, s)
		}
	})
}

// FuzzCursorStateRoundTrip checks that any valid state survives String and ParseCursorState unchanged.
func FuzzCursorStateRoundTrip(f *testing.F) {

	f.Add(0, int64(1), "", "next")
	f.Add(3, int64(10), "cursor-value", "prev")

	f.Fuzz(func(t *testing.T, idx int, page int64, cursor string, dir string) {

		if idx < 0 || page < 0 {
			t.Skip()
		}

		in := MultiDatabaseCursorState{
			DatabaseIndex: idx,
			Page:          page,
			Cursor:        cursor,
			Direction:     MultiDatabaseDirection(dir),
		}

		s := in.String()

		if s == "" {
			// Marshaling fails for values which can't be encoded (for example, invalid UTF-8).
			t.Skip()
		}

		out, err := ParseCursorState(s)

		if err != nil {
			t.Fatalf("Failed to parse %q, %v", s, err)
		}

		if out != in {
			t.Fatalf("Round trip mismatch, got %+v, expected %+v", out, in)
		}
	})
}
