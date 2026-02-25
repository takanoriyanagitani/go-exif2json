package exif2json_test

import (
	"bytes"
	"testing"

	ej "github.com/takanoriyanagitani/go-exif2json"
)

func TestReaderToExifBytes(t *testing.T) {
	t.Parallel()
	data := []byte("hello world")
	limit := int64(5)
	rdr := bytes.NewReader(data)
	got, err := ej.ReaderToExifBytes(rdr, limit)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != int(limit) {
		t.Errorf("expected length %d, got %d", limit, len(got))
	}
	if string(got) != "hello" {
		t.Errorf("expected 'hello', got %s", string(got))
	}
}
