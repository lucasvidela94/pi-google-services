package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sombi/pi-google-services/internal/mcp"
	"github.com/sombi/pi-google-services/internal/tasks"
)

// TasksService implements the Service interface for Google Tasks.
type TasksService struct {
	api *tasks.Service
}

// NewTasks creates a TasksService from the Tasks API wrapper.
func NewTasks(api *tasks.Service) *TasksService {
	return &TasksService{api: api}
}

func (s *TasksService) Name() string { return "tasks" }

func (s *TasksService) Scopes() []string {
	return []string{"https://www.googleapis.com/auth/tasks"}
}

func (s *TasksService) Tools() []mcp.ToolDefinition {
	return []mcp.ToolDefinition{
		{
			Name:        "list-tasklists",
			Description: "List all task lists",
			InputSchema: mcp.InputSchema{Type: "object", Properties: map[string]mcp.PropertySchema{}},
		},
		{
			Name:        "list-tasks",
			Description: "List tasks (pending, completed, or all)",
			InputSchema: mcp.InputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"taskListId": {Type: "string", Description: "Task list ID (default: @default)"},
					"status":     {Type: "string", Description: "Filter: pending, completed, or '' for all"},
					"maxResults": {Type: "number", Description: "Max results (default: 50)", Default: 50},
				},
			},
		},
		{
			Name:        "create-task",
			Description: "Create a new task",
			InputSchema: mcp.InputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"taskListId": {Type: "string", Description: "Task list ID (default: @default)"},
					"title":      {Type: "string", Description: "Task title"},
					"parent":     {Type: "string", Description: "Parent task ID to make this task a subtask; omit for top level"},
					"notes":      {Type: "string", Description: "Optional notes"},
					"dueDate":    {Type: "string", Description: "Due date (YYYY-MM-DD)"},
				},
				Required: []string{"title"},
			},
		},
		{
			Name:        "update-task",
			Description: "Update an existing task in place: rename it, edit notes, change status or move it to another date (dueDate) without deleting and recreating it",
			InputSchema: mcp.InputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"taskListId": {Type: "string", Description: "Task list ID (default: @default)"},
					"taskId":     {Type: "string", Description: "Task ID to update"},
					"title":      {Type: "string", Description: "New title"},
					"notes":      {Type: "string", Description: "New notes"},
					"status":     {Type: "string", Description: "New status: needsAction or completed"},
					"dueDate":    {Type: "string", Description: "New due date (YYYY-MM-DD) or RFC 3339 datetime to move the task in place"},
				},
				Required: []string{"taskId"},
			},
		},
		{
			Name:        "move-task",
			Description: "Move a task to another task list or to another position within its list (parent/previous) without deleting and recreating it",
			InputSchema: mcp.InputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"taskListId":            {Type: "string", Description: "Source task list ID (default: @default)"},
					"taskId":                {Type: "string", Description: "Task ID to move"},
					"destinationTaskListId": {Type: "string", Description: "Destination task list ID; omit to move within the current list"},
					"parent":                {Type: "string", Description: "New parent task ID; omit for top level"},
					"previous":              {Type: "string", Description: "New previous sibling task ID; omit for first position"},
				},
				Required: []string{"taskId"},
			},
		},
		{
			Name:        "complete-task",
			Description: "Mark a task as completed",
			InputSchema: mcp.InputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"taskListId": {Type: "string", Description: "Task list ID (default: @default)"},
					"taskId":     {Type: "string", Description: "Task ID to complete"},
				},
				Required: []string{"taskId"},
			},
		},
		{
			Name:        "delete-task",
			Description: "Delete a task",
			InputSchema: mcp.InputSchema{
				Type: "object",
				Properties: map[string]mcp.PropertySchema{
					"taskListId": {Type: "string", Description: "Task list ID (default: @default)"},
					"taskId":     {Type: "string", Description: "Task ID to delete"},
				},
				Required: []string{"taskId"},
			},
		},
	}
}

func (s *TasksService) Handle(ctx context.Context, toolName string, params json.RawMessage) (interface{}, *mcp.RPCError) {
	switch toolName {
	case "list-tasklists":
		return s.handleListTaskLists(ctx)
	case "list-tasks":
		return s.handleListTasks(ctx, params)
	case "create-task":
		return s.handleCreateTask(ctx, params)
	case "update-task":
		return s.handleUpdateTask(ctx, params)
	case "move-task":
		return s.handleMoveTask(ctx, params)
	case "complete-task":
		return s.handleCompleteTask(ctx, params)
	case "delete-task":
		return s.handleDeleteTask(ctx, params)
	default:
		return nil, &mcp.RPCError{Code: -32601, Message: fmt.Sprintf("Tasks tool not found: %s", toolName)}
	}
}

func (s *TasksService) handleListTaskLists(ctx context.Context) (interface{}, *mcp.RPCError) {
	lists, err := s.api.ListTaskLists(ctx)
	if err != nil {
		return nil, &mcp.RPCError{Code: -32603, Message: "Failed to list task lists", Data: err.Error()}
	}
	var b strings.Builder
	if len(lists) == 0 {
		b.WriteString("No task lists found.")
	} else {
		for _, l := range lists {
			fmt.Fprintf(&b, "📋 %s\n  ID: %s\n", l.Title, l.ID)
		}
	}
	return contentResponse(b.String()), nil
}

func (s *TasksService) handleListTasks(ctx context.Context, params json.RawMessage) (interface{}, *mcp.RPCError) {
	var args struct {
		TaskListID string `json:"taskListId"`
		Status     string `json:"status"`
		MaxResults int64  `json:"maxResults"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, &mcp.RPCError{Code: -32602, Message: "Invalid arguments", Data: err.Error()}
	}

	items, err := s.api.ListTasks(ctx, args.TaskListID, args.Status, args.MaxResults)
	if err != nil {
		return nil, &mcp.RPCError{Code: -32603, Message: "Failed to list tasks", Data: err.Error()}
	}

	return contentResponse(formatTaskSummaries(items)), nil
}

func formatTaskSummaries(items []*tasks.TaskSummary) string {
	var b strings.Builder
	if len(items) == 0 {
		return "No tasks found."
	}

	for i, t := range items {
		status := "⬜"
		if t.Status == "completed" {
			status = "✅"
		}
		fmt.Fprintf(&b, "%d. %s %s (ID: %s)", i+1, status, t.Title, t.ID)
		if t.Parent != "" {
			fmt.Fprintf(&b, " (parent: %s)", t.Parent)
		}
		if t.Due != "" {
			fmt.Fprintf(&b, " (due: %s)", t.Due)
		}
		if t.Notes != "" {
			trunc := t.Notes
			if len(trunc) > 80 {
				trunc = trunc[:80] + "..."
			}
			fmt.Fprintf(&b, "\n   📝 %s", trunc)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (s *TasksService) handleCreateTask(ctx context.Context, params json.RawMessage) (interface{}, *mcp.RPCError) {
	var args struct {
		TaskListID string `json:"taskListId"`
		Title      string `json:"title"`
		Notes      string `json:"notes"`
		DueDate    string `json:"dueDate"`
		Parent     string `json:"parent"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, &mcp.RPCError{Code: -32602, Message: "Invalid arguments", Data: err.Error()}
	}
	if args.Title == "" {
		return nil, &mcp.RPCError{Code: -32602, Message: "title required"}
	}

	created, err := s.api.CreateTask(ctx, args.TaskListID, args.Title, args.Notes, args.DueDate, args.Parent)
	if err != nil {
		return nil, &mcp.RPCError{Code: -32603, Message: "Failed to create task", Data: err.Error()}
	}

	dueInfo := ""
	if created.Due != "" {
		dueInfo = fmt.Sprintf("\n   Due: %s", created.Due)
	}
	return contentResponse(fmt.Sprintf("✅ Task created: %s%s\n   ID: %s", created.Title, dueInfo, created.Id)), nil
}

func (s *TasksService) handleUpdateTask(ctx context.Context, params json.RawMessage) (interface{}, *mcp.RPCError) {
	var args struct {
		TaskListID string `json:"taskListId"`
		TaskID     string `json:"taskId"`
		Title      string `json:"title"`
		Notes      string `json:"notes"`
		Status     string `json:"status"`
		DueDate    string `json:"dueDate"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, &mcp.RPCError{Code: -32602, Message: "Invalid arguments", Data: err.Error()}
	}
	if args.TaskID == "" {
		return nil, &mcp.RPCError{Code: -32602, Message: "taskId required"}
	}
	if args.Title == "" && args.Notes == "" && args.Status == "" && args.DueDate == "" {
		return nil, &mcp.RPCError{Code: -32602, Message: "at least one of title, notes, status, dueDate required"}
	}

	updated, err := s.api.UpdateTask(ctx, args.TaskListID, args.TaskID, args.Title, args.Notes, args.Status, args.DueDate)
	if err != nil {
		return nil, &mcp.RPCError{Code: -32603, Message: "Failed to update task", Data: err.Error()}
	}

	dueInfo := ""
	if updated.Due != "" {
		dueInfo = fmt.Sprintf("\n   Due: %s", updated.Due)
	}
	return contentResponse(fmt.Sprintf("✅ Task updated: %s%s\n   ID: %s", updated.Title, dueInfo, updated.Id)), nil
}

func (s *TasksService) handleMoveTask(ctx context.Context, params json.RawMessage) (interface{}, *mcp.RPCError) {
	var args struct {
		TaskListID            string `json:"taskListId"`
		TaskID                string `json:"taskId"`
		DestinationTaskListID string `json:"destinationTaskListId"`
		Parent                string `json:"parent"`
		Previous              string `json:"previous"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, &mcp.RPCError{Code: -32602, Message: "Invalid arguments", Data: err.Error()}
	}
	if args.TaskID == "" {
		return nil, &mcp.RPCError{Code: -32602, Message: "taskId required"}
	}
	if args.DestinationTaskListID == "" && args.Parent == "" && args.Previous == "" {
		return nil, &mcp.RPCError{Code: -32602, Message: "at least one of destinationTaskListId, parent, previous required"}
	}

	moved, err := s.api.MoveTask(ctx, args.TaskListID, args.TaskID, args.DestinationTaskListID, args.Parent, args.Previous)
	if err != nil {
		return nil, &mcp.RPCError{Code: -32603, Message: "Failed to move task", Data: err.Error()}
	}

	return contentResponse(fmt.Sprintf("✅ Task moved: %s\n   ID: %s", moved.Title, moved.Id)), nil
}

func (s *TasksService) handleCompleteTask(ctx context.Context, params json.RawMessage) (interface{}, *mcp.RPCError) {
	var args struct {
		TaskListID string `json:"taskListId"`
		TaskID     string `json:"taskId"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, &mcp.RPCError{Code: -32602, Message: "Invalid arguments", Data: err.Error()}
	}
	if args.TaskID == "" {
		return nil, &mcp.RPCError{Code: -32602, Message: "taskId required"}
	}

	updated, err := s.api.CompleteTask(ctx, args.TaskListID, args.TaskID)
	if err != nil {
		return nil, &mcp.RPCError{Code: -32603, Message: "Failed to complete task", Data: err.Error()}
	}

	return contentResponse(fmt.Sprintf("✅ Task completed: %s", updated.Title)), nil
}

func (s *TasksService) handleDeleteTask(ctx context.Context, params json.RawMessage) (interface{}, *mcp.RPCError) {
	var args struct {
		TaskListID string `json:"taskListId"`
		TaskID     string `json:"taskId"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, &mcp.RPCError{Code: -32602, Message: "Invalid arguments", Data: err.Error()}
	}
	if args.TaskID == "" {
		return nil, &mcp.RPCError{Code: -32602, Message: "taskId required"}
	}

	if err := s.api.DeleteTask(ctx, args.TaskListID, args.TaskID); err != nil {
		return nil, &mcp.RPCError{Code: -32603, Message: "Failed to delete task", Data: err.Error()}
	}

	return contentResponse(fmt.Sprintf("✅ Task deleted (ID: %s)", args.TaskID)), nil
}
