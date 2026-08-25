package delayqueue

import (
	"context"
	"errors"
	"testing"
)

func TestBug02_SentinelErrorWrapChain(t *testing.T) {
	b, _ := New(Options{})
	defer b.Close()
	_ = b.Enqueue(context.Background(), "t1", "q", []byte("p"))
	err := b.Enqueue(context.Background(), "t1", "q", []byte("p"))
	if err == nil {
		t.Fatal("expected duplicate error")
	}
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("want errors.Is ErrInvalid, got %v", err)
	}
	err = b.Ack("w", "missing")
	if err == nil {
		t.Fatal("expected not found")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want errors.Is ErrNotFound, got %v", err)
	}
}
