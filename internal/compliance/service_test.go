package compliance

import (
	"testing"
)

func TestSnapshotStatuses(t *testing.T) {
	if StatusOK != "ok" {
		t.Fatalf("expected StatusOK = 'ok', got %q", StatusOK)
	}
	if StatusAlert != "alert" {
		t.Fatalf("expected StatusAlert = 'alert', got %q", StatusAlert)
	}
	if StatusCritical != "critical" {
		t.Fatalf("expected StatusCritical = 'critical', got %q", StatusCritical)
	}
}

func TestNewService(t *testing.T) {
	svc := NewService(nil, nil)
	if svc == nil {
		t.Fatal("expected non-nil service")
	}
	if svc.repo != nil {
		t.Fatal("expected nil repo")
	}
	if svc.floatSvc != nil {
		t.Fatal("expected nil floatSvc")
	}
}

func TestGetAlertCounts_NilRepo(t *testing.T) {
	// With nil repo, we expect a panic or nil deref — this tests NewService wiring only
	svc := NewService(nil, nil)
	if svc == nil {
		t.Fatal("service should not be nil")
	}
}
