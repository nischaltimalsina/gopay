package cache

import (
	"testing"
)

func TestNew_InvalidURL(t *testing.T) {
	_, err := New("not-a-url")
	if err == nil {
		t.Fatal("expected error for invalid redis URL")
	}
}

func TestNew_ValidURL(t *testing.T) {
	c, err := New("redis://localhost:6379/0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c == nil {
		t.Fatal("expected non-nil client")
	}
	_ = c.Close()
}

func TestBlacklistPrefix(t *testing.T) {
	if blacklistPrefix != "bl:" {
		t.Fatalf("expected 'bl:' prefix, got %q", blacklistPrefix)
	}
}
