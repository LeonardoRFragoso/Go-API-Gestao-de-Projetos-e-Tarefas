package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TaskPriority string

const (
	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
	PriorityUrgent TaskPriority = "urgent"
)

// DoneListNames are the board list names that mark a task as completed.
// Used to compute subtask progress (x/y done) for a parent task.
var DoneListNames = []string{"Done", "Concluído", "Concluido", "Feito"}

type Task struct {
	ID          uuid.UUID    `gorm:"type:uuid;primary_key" json:"id"`
	Title       string       `gorm:"not null" json:"title"`
	Description string       `json:"description,omitempty"`
	Position    int          `gorm:"not null;default:0" json:"position"`
	Priority    TaskPriority `gorm:"type:varchar(20);default:'medium'" json:"priority"`
	DueDate     *time.Time   `json:"due_date,omitempty"`
	ListID      uuid.UUID    `gorm:"type:uuid;not null" json:"list_id"`
	CreatorID   uuid.UUID    `gorm:"type:uuid;not null" json:"creator_id"`
	// ParentID links a subtask to its parent task. Nil means a top-level
	// (principal) task. Nesting is limited to one level: a subtask cannot
	// itself have subtasks (enforced in the service layer).
	ParentID  *uuid.UUID     `gorm:"type:uuid;index" json:"parent_id,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	List      List      `gorm:"foreignKey:ListID" json:"list,omitempty"`
	Creator   User      `gorm:"foreignKey:CreatorID" json:"creator,omitempty"`
	Assignees []User    `gorm:"many2many:task_assignees;" json:"assignees,omitempty"`
	Comments  []Comment `gorm:"foreignKey:TaskID" json:"comments,omitempty"`
	Labels    []Label   `gorm:"many2many:task_labels;" json:"labels,omitempty"`
	Parent    *Task     `gorm:"foreignKey:ParentID" json:"-"`
	Subtasks  []Task    `gorm:"foreignKey:ParentID" json:"-"`

	// Subtask progress, filled by the repository layer (not persisted).
	SubtaskTotalCount int `gorm:"-" json:"-"`
	SubtaskDoneCount  int `gorm:"-" json:"-"`
}

func (t *Task) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

type TaskAssignee struct {
	TaskID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	AssignedAt time.Time `gorm:"autoCreateTime"`
}

type TaskResponse struct {
	ID           uuid.UUID       `json:"id"`
	Title        string          `json:"title"`
	Description  string          `json:"description,omitempty"`
	Position     int             `json:"position"`
	Priority     TaskPriority    `json:"priority"`
	DueDate      *time.Time      `json:"due_date,omitempty"`
	ListID       uuid.UUID       `json:"list_id"`
	CreatorID    uuid.UUID       `json:"creator_id"`
	ParentID     *uuid.UUID      `json:"parent_id,omitempty"`
	Creator      *UserResponse   `json:"creator,omitempty"`
	Assignees    []UserResponse  `json:"assignees,omitempty"`
	Labels       []LabelResponse `json:"labels,omitempty"`
	CommentCount int             `json:"comment_count"`
	// Subtasks is populated on the task-detail response (one level deep).
	Subtasks []TaskResponse `json:"subtasks,omitempty"`
	// Subtask progress of this task: done/total subtasks. A subtask counts
	// as done when it sits in a list named in DoneListNames.
	SubtaskTotal int       `json:"subtask_total"`
	SubtaskDone  int       `json:"subtask_done"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (t *Task) ToResponse() TaskResponse {
	assignees := make([]UserResponse, 0, len(t.Assignees))
	for _, a := range t.Assignees {
		assignees = append(assignees, a.ToResponse())
	}

	labels := make([]LabelResponse, 0, len(t.Labels))
	for _, l := range t.Labels {
		labels = append(labels, l.ToResponse())
	}

	subtasks := make([]TaskResponse, 0, len(t.Subtasks))
	for i := range t.Subtasks {
		subtasks = append(subtasks, t.Subtasks[i].ToResponse())
	}

	resp := TaskResponse{
		ID:           t.ID,
		Title:        t.Title,
		Description:  t.Description,
		Position:     t.Position,
		Priority:     t.Priority,
		DueDate:      t.DueDate,
		ListID:       t.ListID,
		CreatorID:    t.CreatorID,
		ParentID:     t.ParentID,
		Assignees:    assignees,
		Labels:       labels,
		CommentCount: len(t.Comments),
		SubtaskTotal: t.SubtaskTotalCount,
		SubtaskDone:  t.SubtaskDoneCount,
		CreatedAt:    t.CreatedAt,
		UpdatedAt:    t.UpdatedAt,
	}
	if len(subtasks) > 0 {
		resp.Subtasks = subtasks
	}

	if t.Creator.ID != uuid.Nil {
		creatorResp := t.Creator.ToResponse()
		resp.Creator = &creatorResp
	}

	return resp
}
