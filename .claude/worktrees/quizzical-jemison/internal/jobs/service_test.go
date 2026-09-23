package jobs

import (
	"context"
	"strings"
	"testing"
)

func TestEnqueue_Validation(t *testing.T) {
	svc := NewService(nil)

	_, err := svc.Enqueue(context.Background(), EnqueueRequest{JobType: ""})
	if err == nil {
		t.Fatal("expected error for empty job type")
	}
	if !strings.Contains(err.Error(), "job type is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}
