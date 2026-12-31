package service

import (
	"errors"
	"sort"
	"testing"

	"github.com/google/uuid"
	"github.com/taskmanager/backend/internal/models"
	"github.com/taskmanager/backend/internal/repository"
)

// fakeTaskRepo is an in-memory TaskRepository used to exercise the subtask
// rules of the service without a database.
type fakeTaskRepo struct {
	tasks     map[uuid.UUID]*models.Task
	listBoard map[uuid.UUID]uuid.UUID // listID -> boardID
	listName  map[uuid.UUID]string    // listID -> name
}

func newFakeTaskRepo() *fakeTaskRepo {
	return &fakeTaskRepo{
		tasks:     make(map[uuid.UUID]*models.Task),
		listBoard: make(map[uuid.UUID]uuid.UUID),
		listName:  make(map[uuid.UUID]string),
	}
}

func (f *fakeTaskRepo) addList(boardID uuid.UUID, name string) uuid.UUID {
	id := uuid.New()
	f.listBoard[id] = boardID
	f.listName[id] = name
	return id
}

func (f *fakeTaskRepo) Create(task *models.Task) error {
	if task.ID == uuid.Nil {
		task.ID = uuid.New()
	}
	f.tasks[task.ID] = task
	return nil
}

func (f *fakeTaskRepo) FindByID(id uuid.UUID) (*models.Task, error) {
	t, ok := f.tasks[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return t, nil
}

func (f *fakeTaskRepo) FindByIDWithDetails(id uuid.UUID) (*models.Task, error) {
	t, err := f.FindByID(id)
	if err != nil {
		return nil, err
	}
	t.Subtasks = nil
	for _, other := range f.tasks {
		if other.ParentID != nil && *other.ParentID == id {
			t.Subtasks = append(t.Subtasks, *other)
		}
	}
	sort.Slice(t.Subtasks, func(i, j int) bool { return t.Subtasks[i].Position < t.Subtasks[j].Position })
	progress, _ := f.SubtaskProgress([]uuid.UUID{id})
	t.SubtaskTotalCount = progress[id].Total
	t.SubtaskDoneCount = progress[id].Done
	return t, nil
}

func (f *fakeTaskRepo) Update(task *models.Task) error {
	f.tasks[task.ID] = task
	return nil
}

func (f *fakeTaskRepo) Delete(id uuid.UUID) error {
	delete(f.tasks, id)
	return nil
}

func (f *fakeTaskRepo) ListByList(listID uuid.UUID) ([]models.Task, error) {
	var out []models.Task
	for _, t := range f.tasks {
		if t.ListID == listID {
			out = append(out, *t)
		}
	}
	return out, nil
}

func (f *fakeTaskRepo) ListByParent(parentID uuid.UUID) ([]models.Task, error) {
	var out []models.Task
	for _, t := range f.tasks {
		if t.ParentID != nil && *t.ParentID == parentID {
			out = append(out, *t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Position < out[j].Position })
	return out, nil
}

func (f *fakeTaskRepo) SubtaskProgress(parentIDs []uuid.UUID) (map[uuid.UUID]repository.SubtaskProgress, error) {
	progress := make(map[uuid.UUID]repository.SubtaskProgress)
	wanted := make(map[uuid.UUID]bool, len(parentIDs))
	for _, id := range parentIDs {
		wanted[id] = true
	}
	for _, t := range f.tasks {
		if t.ParentID == nil || !wanted[*t.ParentID] {
			continue
		}
		p := progress[*t.ParentID]
		p.Total++
		for _, name := range models.DoneListNames {
			if f.listName[t.ListID] == name {
				p.Done++
			}
		}
		progress[*t.ParentID] = p
	}
	return progress, nil
}

func (f *fakeTaskRepo) DetachSubtasks(parentID uuid.UUID) error {
	for _, t := range f.tasks {
		if t.ParentID != nil && *t.ParentID == parentID {
			t.ParentID = nil
		}
	}
	return nil
}

func (f *fakeTaskRepo) BoardIDOfTask(taskID uuid.UUID) (uuid.UUID, error) {
	t, err := f.FindByID(taskID)
	if err != nil {
		return uuid.Nil, err
	}
	return f.listBoard[t.ListID], nil
}

func (f *fakeTaskRepo) BoardIDOfList(listID uuid.UUID) (uuid.UUID, error) {
	b, ok := f.listBoard[listID]
	if !ok {
		return uuid.Nil, errors.New("list not found")
	}
	return b, nil
}

func (f *fakeTaskRepo) GetMaxPosition(listID uuid.UUID) (int, error) {
	max := 0
	for _, t := range f.tasks {
		if t.ListID == listID && t.Position > max {
			max = t.Position
		}
	}
	return max, nil
}

func (f *fakeTaskRepo) UpdatePositions(listID uuid.UUID, positions map[uuid.UUID]int) error {
	for id, pos := range positions {
		if t, ok := f.tasks[id]; ok {
			t.Position = pos
		}
	}
	return nil
}

func (f *fakeTaskRepo) MoveTask(taskID, newListID uuid.UUID, newPosition int) error {
	t, err := f.FindByID(taskID)
	if err != nil {
		return err
	}
	t.ListID = newListID
	t.Position = newPosition
	return nil
}

func (f *fakeTaskRepo) AddAssignee(taskID, userID uuid.UUID) error    { return nil }
func (f *fakeTaskRepo) RemoveAssignee(taskID, userID uuid.UUID) error { return nil }
func (f *fakeTaskRepo) AddLabel(taskID, labelID uuid.UUID) error      { return nil }
func (f *fakeTaskRepo) RemoveLabel(taskID, labelID uuid.UUID) error   { return nil }

func (f *fakeTaskRepo) Search(query string, projectID uuid.UUID, page, limit int) ([]models.Task, int64, error) {
	return nil, 0, nil
}

func (f *fakeTaskRepo) GetTaskStatsByUser(userID uuid.UUID) (map[string]int, error) {
	return map[string]int{}, nil
}

func (f *fakeTaskRepo) GetWeeklyCompletedTasks(userID uuid.UUID) ([]int, error) {
	return make([]int, 7), nil
}

// --- tests ---

type subtaskFixture struct {
	repo    *fakeTaskRepo
	svc     TaskService
	creator uuid.UUID
	board   uuid.UUID
	todo    uuid.UUID
	doing   uuid.UUID
	done    uuid.UUID
}

func newSubtaskFixture() *subtaskFixture {
	repo := newFakeTaskRepo()
	board := uuid.New()
	return &subtaskFixture{
		repo:    repo,
		svc:     NewTaskService(repo),
		creator: uuid.New(),
		board:   board,
		todo:    repo.addList(board, "A fazer"),
		doing:   repo.addList(board, "Fazendo"),
		done:    repo.addList(board, "Feito"),
	}
}

func (fx *subtaskFixture) createTask(t *testing.T, title string, listID uuid.UUID, parentID *uuid.UUID) *models.Task {
	t.Helper()
	task, err := fx.svc.Create(title, "", models.PriorityMedium, nil, listID, fx.creator, parentID)
	if err != nil {
		t.Fatalf("create %q: %v", title, err)
	}
	return task
}

func TestCreateSubtaskAndList(t *testing.T) {
	fx := newSubtaskFixture()
	parent := fx.createTask(t, "Principal", fx.todo, nil)

	sub := fx.createTask(t, "Subtarefa 1", fx.todo, &parent.ID)
	if sub.ParentID == nil || *sub.ParentID != parent.ID {
		t.Fatalf("expected subtask parent_id=%s, got %v", parent.ID, sub.ParentID)
	}

	subs, err := fx.svc.ListSubtasks(parent.ID)
	if err != nil {
		t.Fatalf("list subtasks: %v", err)
	}
	if len(subs) != 1 || subs[0].ID != sub.ID {
		t.Fatalf("expected exactly the created subtask, got %+v", subs)
	}
}

func TestCreateSubtaskParentNotFound(t *testing.T) {
	fx := newSubtaskFixture()
	ghost := uuid.New()
	_, err := fx.svc.Create("Orfã", "", models.PriorityMedium, nil, fx.todo, fx.creator, &ghost)
	if err != ErrParentNotFound {
		t.Fatalf("expected ErrParentNotFound, got %v", err)
	}
}

func TestCreateSubtaskParentIsSubtask(t *testing.T) {
	fx := newSubtaskFixture()
	parent := fx.createTask(t, "Principal", fx.todo, nil)
	sub := fx.createTask(t, "Subtarefa", fx.todo, &parent.ID)

	_, err := fx.svc.Create("Neta", "", models.PriorityMedium, nil, fx.todo, fx.creator, &sub.ID)
	if err != ErrParentIsSubtask {
		t.Fatalf("expected ErrParentIsSubtask, got %v", err)
	}
}

func TestCreateSubtaskDifferentBoard(t *testing.T) {
	fx := newSubtaskFixture()
	otherBoard := uuid.New()
	otherList := fx.repo.addList(otherBoard, "A fazer")
	parent := fx.createTask(t, "Principal de outro board", otherList, nil)

	_, err := fx.svc.Create("Subtarefa cruzada", "", models.PriorityMedium, nil, fx.todo, fx.creator, &parent.ID)
	if err != ErrParentDifferentBoard {
		t.Fatalf("expected ErrParentDifferentBoard, got %v", err)
	}
}

func TestSubtaskProgressCountsDoneByList(t *testing.T) {
	fx := newSubtaskFixture()
	parent := fx.createTask(t, "Principal", fx.todo, nil)
	s1 := fx.createTask(t, "Sub 1", fx.todo, &parent.ID)
	fx.createTask(t, "Sub 2", fx.todo, &parent.ID)
	fx.createTask(t, "Sub 3", fx.doing, &parent.ID)

	// Conclude one subtask: move it to the "Feito" list.
	if _, err := fx.svc.Move(s1.ID, fx.done, 1); err != nil {
		t.Fatalf("move subtask to done list: %v", err)
	}

	got, err := fx.svc.GetByIDWithDetails(parent.ID)
	if err != nil {
		t.Fatalf("get parent: %v", err)
	}
	if got.SubtaskTotalCount != 3 || got.SubtaskDoneCount != 1 {
		t.Fatalf("expected progress 1/3, got %d/%d", got.SubtaskDoneCount, got.SubtaskTotalCount)
	}
	resp := got.ToResponse()
	if resp.SubtaskTotal != 3 || resp.SubtaskDone != 1 {
		t.Fatalf("response progress mismatch: %+v", resp)
	}
	if len(resp.Subtasks) != 3 {
		t.Fatalf("expected 3 nested subtasks in response, got %d", len(resp.Subtasks))
	}
}

func TestUpdateAttachDetachAndSelfParent(t *testing.T) {
	fx := newSubtaskFixture()
	parent := fx.createTask(t, "Principal", fx.todo, nil)
	child := fx.createTask(t, "Livre", fx.todo, nil)

	// Attach.
	updated, err := fx.svc.Update(child.ID, "", "", "", nil, true, &parent.ID)
	if err != nil {
		t.Fatalf("attach: %v", err)
	}
	if updated.ParentID == nil || *updated.ParentID != parent.ID {
		t.Fatalf("expected parent %s, got %v", parent.ID, updated.ParentID)
	}

	// No parent field in the update: parent stays.
	updated, err = fx.svc.Update(child.ID, "Livre v2", "", "", nil, false, nil)
	if err != nil {
		t.Fatalf("update without parent: %v", err)
	}
	if updated.ParentID == nil || *updated.ParentID != parent.ID {
		t.Fatalf("parent should be unchanged, got %v", updated.ParentID)
	}

	// Detach with explicit nil.
	updated, err = fx.svc.Update(child.ID, "", "", "", nil, true, nil)
	if err != nil {
		t.Fatalf("detach: %v", err)
	}
	if updated.ParentID != nil {
		t.Fatalf("expected detached task, got parent %v", updated.ParentID)
	}

	// A task cannot be its own parent.
	_, err = fx.svc.Update(parent.ID, "", "", "", nil, true, &parent.ID)
	if err != ErrParentSelf {
		t.Fatalf("expected ErrParentSelf, got %v", err)
	}
}

func TestUpdateTaskWithSubtasksCannotBecomeSubtask(t *testing.T) {
	fx := newSubtaskFixture()
	parent := fx.createTask(t, "Principal", fx.todo, nil)
	fx.createTask(t, "Subtarefa", fx.todo, &parent.ID)
	other := fx.createTask(t, "Outra principal", fx.todo, nil)

	_, err := fx.svc.Update(parent.ID, "", "", "", nil, true, &other.ID)
	if err != ErrHasSubtasks {
		t.Fatalf("expected ErrHasSubtasks, got %v", err)
	}
}

func TestDeleteParentDetachesSubtasks(t *testing.T) {
	fx := newSubtaskFixture()
	parent := fx.createTask(t, "Principal", fx.todo, nil)
	sub := fx.createTask(t, "Subtarefa", fx.todo, &parent.ID)

	if err := fx.svc.Delete(parent.ID); err != nil {
		t.Fatalf("delete parent: %v", err)
	}
	got, err := fx.svc.GetByID(sub.ID)
	if err != nil {
		t.Fatalf("subtask should survive parent deletion: %v", err)
	}
	if got.ParentID != nil {
		t.Fatalf("subtask should be detached, got parent %v", got.ParentID)
	}
}
