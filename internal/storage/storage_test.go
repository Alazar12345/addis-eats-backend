package storage

import (
	"bytes"
	"context"
	"io"
	"testing"
)

func TestLocalStoreSaveOpenDeleteAndTraversal(t *testing.T) {
	dir := t.TempDir()
	store, err := NewLocal(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if err := store.Save(ctx, "../../etc/passwd", bytes.NewReader([]byte("nope"))); err != ErrUnsafePath {
		t.Fatalf("expected ErrUnsafePath, got %v", err)
	}

	key := "dishes/ab/abcdef1234567890.png"
	want := []byte("fake-image-bytes")
	if err := store.Save(ctx, key, bytes.NewReader(want)); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	rc, err := store.Open(ctx, key)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if !bytes.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}

	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := store.Open(ctx, key); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}
