package models

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestTaskResponseIncludesParentAndProgress(t *testing.T) {
	parentID := uuid.New()
	sub := Task{
		ID:       uuid.New(),
		Title:    "Subtarefa",
		ListID:   uuid.New(),
		ParentID: &parentID,
	}
	parent := Task{
		ID:                parentID,
		Title:             "Principal",
		ListID:            uuid.New(),
		Subtasks:          []Task{sub},
		SubtaskTotalCount: 1,
		SubtaskDoneCount:  0,
	}

	resp := parent.ToResponse()
	if resp.ParentID != nil {
		t.Errorf("top-level task should have no parent_id, got %v", resp.ParentID)
	}
	if resp.SubtaskTotal != 1 || resp.SubtaskDone != 0 {
		t.Errorf("expected progress 0/1, got %d/%d", resp.SubtaskDone, resp.SubtaskTotal)
	}
	if len(resp.Subtasks) != 1 {
		t.Fatalf("expected 1 nested subtask, got %d", len(resp.Subtasks))
	}
	if resp.Subtasks[0].ParentID == nil || *resp.Subtasks[0].ParentID != parentID {
		t.Errorf("subtask response should carry parent_id=%s", parentID)
	}

	raw, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := decoded["parent_id"]; ok {
		t.Errorf("parent_id should be omitted for top-level tasks: %s", raw)
	}
	if decoded["subtask_total"].(float64) != 1 {
		t.Errorf("subtask_total missing/wrong in JSON: %s", raw)
	}
}
