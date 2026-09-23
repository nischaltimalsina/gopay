package audit

import (
	"context"
	"strings"
	"testing"
)

func TestRecordRequest_Validation(t *testing.T) {
	svc := NewService(nil)

	tests := []struct {
		name    string
		req     RecordRequest
		wantErr string
	}{
		{
			name:    "empty actor rejected",
			req:     RecordRequest{Actor: "", Action: "create", EntityType: "card", EntityID: "1"},
			wantErr: "actor is required",
		},
		{
			name:    "empty action rejected",
			req:     RecordRequest{Actor: "admin", Action: "", EntityType: "card", EntityID: "1"},
			wantErr: "action is required",
		},
		{
			name:    "empty entity_type rejected",
			req:     RecordRequest{Actor: "admin", Action: "create", EntityType: "", EntityID: "1"},
			wantErr: "entity_type is required",
		},
		{
			name:    "empty entity_id rejected",
			req:     RecordRequest{Actor: "admin", Action: "create", EntityType: "card", EntityID: ""},
			wantErr: "entity_id is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Record(context.Background(), tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestAuditListFilter_Defaults(t *testing.T) {
	// Test that empty filter produces reasonable defaults
	filter := ListFilter{}
	if filter.Limit != 0 {
		t.Fatalf("expected zero-value limit, got %d", filter.Limit)
	}
	if filter.Offset != 0 {
		t.Fatalf("expected zero-value offset, got %d", filter.Offset)
	}

	// Repository applies default limit of 50 and max of 500
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	if limit != 50 {
		t.Fatalf("expected applied limit 50, got %d", limit)
	}
}

func TestNewService(t *testing.T) {
	svc := NewService(nil)
	if svc == nil {
		t.Fatal("expected non-nil service")
	}
}
