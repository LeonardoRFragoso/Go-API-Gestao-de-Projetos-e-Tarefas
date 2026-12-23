package repository

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/taskmanager/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Integration test for the subtask queries. Skipped unless
// TASKFLOW_INTEGRATION_DSN points to a disposable Postgres database:
//
//	TASKFLOW_INTEGRATION_DSN="host=127.0.0.1 port=5432 user=postgres dbname=taskflow_test sslmode=disable" go test ./internal/repository/
func TestTaskRepositorySubtasksIntegration(t *testing.T) {
	dsn := os.Getenv("TASKFLOW_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("TASKFLOW_INTEGRATION_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.Project{}, &models.Board{}, &models.List{}, &models.Task{}, &models.TaskAssignee{}, &models.Comment{}, &models.Label{}, &models.TaskLabel{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// The parent_id column must exist after migration.
	if !db.Migrator().HasColumn(&models.Task{}, "parent_id") {
		t.Fatal("tasks.parent_id column missing after AutoMigrate")
	}

	repo := NewTaskRepository(db)

	user := models.User{ID: uuid.New(), Name: "Tester", Email: "tester-" + uuid.NewString() + "@example.com", Password: "x"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	project := models.Project{ID: uuid.New(), Name: "P", OwnerID: user.ID}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("create project: %v", err)
	}
	board := models.Board{ID: uuid.New(), Name: "B", ProjectID: project.ID}
	if err := db.Create(&board).Error; err != nil {
		t.Fatalf("create board: %v", err)
	}
	mkList := func(name string, pos int) models.List {
		l := models.List{ID: uuid.New(), Name: name, Position: pos, BoardID: board.ID}
		if err := db.Create(&l).Error; err != nil {
			t.Fatalf("create list: %v", err)
		}
		return l
	}
	todo := mkList("A fazer", 0)
	done := mkList("Feito", 1)

	parent := &models.Task{Title: "Principal", ListID: todo.ID, CreatorID: user.ID, Position: 1}
	if err := repo.Create(parent); err != nil {
		t.Fatalf("create parent: %v", err)
	}
	mkSub := func(title string, listID uuid.UUID, pos int) *models.Task {
		s := &models.Task{Title: title, ListID: listID, CreatorID: user.ID, Position: pos, ParentID: &parent.ID}
		if err := repo.Create(s); err != nil {
			t.Fatalf("create subtask: %v", err)
		}
		return s
	}
	s1 := mkSub("Sub 1", todo.ID, 1)
	mkSub("Sub 2", done.ID, 2)
	mkSub("Sub 3", done.ID, 3)

	subs, err := repo.ListByParent(parent.ID)
	if err != nil {
		t.Fatalf("list by parent: %v", err)
	}
	if len(subs) != 3 {
		t.Fatalf("expected 3 subtasks, got %d", len(subs))
	}

	progress, err := repo.SubtaskProgress([]uuid.UUID{parent.ID})
	if err != nil {
		t.Fatalf("subtask progress: %v", err)
	}
	if progress[parent.ID].Total != 3 || progress[parent.ID].Done != 2 {
		t.Fatalf("expected progress 2/3, got %+v", progress[parent.ID])
	}

	detail, err := repo.FindByIDWithDetails(parent.ID)
	if err != nil {
		t.Fatalf("details: %v", err)
	}
	if len(detail.Subtasks) != 3 {
		t.Fatalf("expected 3 nested subtasks, got %d", len(detail.Subtasks))
	}
	if detail.SubtaskTotalCount != 3 || detail.SubtaskDoneCount != 2 {
		t.Fatalf("expected detail progress 2/3, got %d/%d", detail.SubtaskDoneCount, detail.SubtaskTotalCount)
	}
	resp := detail.ToResponse()
	if resp.SubtaskTotal != 3 || resp.SubtaskDone != 2 || len(resp.Subtasks) != 3 {
		t.Fatalf("response progress mismatch: %+v", resp)
	}
	if resp.Subtasks[0].ParentID == nil || *resp.Subtasks[0].ParentID != parent.ID {
		t.Fatal("subtask response should carry parent_id")
	}

	boardOfTask, err := repo.BoardIDOfTask(parent.ID)
	if err != nil || boardOfTask != board.ID {
		t.Fatalf("board of task: %v %v", boardOfTask, err)
	}
	boardOfList, err := repo.BoardIDOfList(todo.ID)
	if err != nil || boardOfList != board.ID {
		t.Fatalf("board of list: %v %v", boardOfList, err)
	}

	// Detach: subtasks become top-level, parent can then be deleted.
	if err := repo.DetachSubtasks(parent.ID); err != nil {
		t.Fatalf("detach: %v", err)
	}
	subs, err = repo.ListByParent(parent.ID)
	if err != nil || len(subs) != 0 {
		t.Fatalf("expected no subtasks after detach, got %d (%v)", len(subs), err)
	}
	stillThere, err := repo.FindByID(s1.ID)
	if err != nil || stillThere.ParentID != nil {
		t.Fatalf("detached subtask should survive with nil parent: %+v %v", stillThere, err)
	}
}
