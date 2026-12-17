package services

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/sombi/pi-google-services/internal/tasks"
)

func TestUpdateTaskHandleValidation(t *testing.T) {
	svc := NewTasks(&tasks.Service{})

	tests := []struct {
		name    string
		params  string
		wantErr string
	}{
		{
			name:    "missing taskId",
			params:  `{"title":"new title"}`,
			wantErr: "taskId required",
		},
		{
			name:    "no fields to change",
			params:  `{"taskId":"task-123"}`,
			wantErr: "at least one of title, notes, status, dueDate required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, rpcErr := svc.Handle(context.Background(), "update-task", json.RawMessage(tt.params))
			if rpcErr == nil {
				t.Fatal("expected RPC error, got nil")
			}
			if !strings.Contains(rpcErr.Message, tt.wantErr) {
				t.Errorf("RPC error message = %q, want containing %q", rpcErr.Message, tt.wantErr)
			}
		})
	}
}

func TestMoveTaskHandleValidation(t *testing.T) {
	svc := NewTasks(&tasks.Service{})

	tests := []struct {
		name    string
		params  string
		wantErr string
	}{
		{
			name:    "missing taskId",
			params:  `{"destinationTaskListId":"list-2"}`,
			wantErr: "taskId required",
		},
		{
			name:    "no move parameters",
			params:  `{"taskId":"task-123"}`,
			wantErr: "at least one of destinationTaskListId, parent, previous required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, rpcErr := svc.Handle(context.Background(), "move-task", json.RawMessage(tt.params))
			if rpcErr == nil {
				t.Fatal("expected RPC error, got nil")
			}
			if !strings.Contains(rpcErr.Message, tt.wantErr) {
				t.Errorf("RPC error message = %q, want containing %q", rpcErr.Message, tt.wantErr)
			}
		})
	}
}

func TestUpdateTaskToolSchema(t *testing.T) {
	svc := NewTasks(&tasks.Service{})

	var found bool
	for _, tool := range svc.Tools() {
		if tool.Name != "update-task" {
			continue
		}
		found = true
		if _, ok := tool.InputSchema.Properties["dueDate"]; !ok {
			t.Error("update-task schema is missing dueDate")
		}
		if len(tool.InputSchema.Required) != 1 || tool.InputSchema.Required[0] != "taskId" {
			t.Errorf("update-task required = %v, want [taskId]", tool.InputSchema.Required)
		}
	}
	if !found {
		t.Fatal("update-task tool not found")
	}
}

func TestFormatTaskSummaries(t *testing.T) {
	tests := []struct {
		name  string
		items []*tasks.TaskSummary
		want  string
	}{
		{
			name: "empty list",
			want: "No tasks found.",
		},
		{
			name: "pending task includes ID",
			items: []*tasks.TaskSummary{{
				ID:     "task-123",
				Title:  "heyyo",
				Status: "needsAction",
			}},
			want: "1. ⬜ heyyo (ID: task-123)\n",
		},
		{
			name: "completed task includes ID",
			items: []*tasks.TaskSummary{{
				ID:     "task-456",
				Title:  "done",
				Status: "completed",
			}},
			want: "1. ✅ done (ID: task-456)\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatTaskSummaries(tt.items); got != tt.want {
				t.Errorf("formatTaskSummaries() = %q, want %q", got, tt.want)
			}
		})
	}
}
