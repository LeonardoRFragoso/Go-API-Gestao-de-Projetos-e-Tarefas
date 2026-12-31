package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/taskmanager/backend/internal/models"
	"gorm.io/gorm"
)

type TaskRepository interface {
	Create(task *models.Task) error
	FindByID(id uuid.UUID) (*models.Task, error)
	FindByIDWithDetails(id uuid.UUID) (*models.Task, error)
	Update(task *models.Task) error
	Delete(id uuid.UUID) error
	ListByList(listID uuid.UUID) ([]models.Task, error)
	ListByParent(parentID uuid.UUID) ([]models.Task, error)
	SubtaskProgress(parentIDs []uuid.UUID) (map[uuid.UUID]SubtaskProgress, error)
	DetachSubtasks(parentID uuid.UUID) error
	BoardIDOfTask(taskID uuid.UUID) (uuid.UUID, error)
	BoardIDOfList(listID uuid.UUID) (uuid.UUID, error)
	GetMaxPosition(listID uuid.UUID) (int, error)
	UpdatePositions(listID uuid.UUID, positions map[uuid.UUID]int) error
	MoveTask(taskID, newListID uuid.UUID, newPosition int) error
	AddAssignee(taskID, userID uuid.UUID) error
	RemoveAssignee(taskID, userID uuid.UUID) error
	AddLabel(taskID, labelID uuid.UUID) error
	RemoveLabel(taskID, labelID uuid.UUID) error
	Search(query string, projectID uuid.UUID, page, limit int) ([]models.Task, int64, error)
	GetTaskStatsByUser(userID uuid.UUID) (map[string]int, error)
	GetWeeklyCompletedTasks(userID uuid.UUID) ([]int, error)
}

type taskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(task *models.Task) error {
	return r.db.Create(task).Error
}

func (r *taskRepository) FindByID(id uuid.UUID) (*models.Task, error) {
	var task models.Task
	err := r.db.First(&task, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *taskRepository) FindByIDWithDetails(id uuid.UUID) (*models.Task, error) {
	var task models.Task
	err := r.db.Preload("Creator").
		Preload("Assignees").
		Preload("Labels").
		Preload("Comments", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("Comments.User").
		Preload("Subtasks", func(db *gorm.DB) *gorm.DB {
			return db.Order("position ASC")
		}).
		Preload("Subtasks.Assignees").
		Preload("Subtasks.Labels").
		Preload("Subtasks.Creator").
		First(&task, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	if err := FillSubtaskProgress(r.db, []*models.Task{&task}); err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *taskRepository) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

func (r *taskRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Task{}, "id = ?", id).Error
}

func (r *taskRepository) ListByList(listID uuid.UUID) ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Preload("Assignees").Preload("Labels").
		Where("list_id = ?", listID).
		Order("position ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	ptrs := make([]*models.Task, len(tasks))
	for i := range tasks {
		ptrs[i] = &tasks[i]
	}
	if err := FillSubtaskProgress(r.db, ptrs); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *taskRepository) ListByParent(parentID uuid.UUID) ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Preload("Assignees").Preload("Labels").Preload("Creator").
		Where("parent_id = ?", parentID).
		Order("position ASC").
		Find(&tasks).Error
	return tasks, err
}

// SubtaskProgress holds the done/total subtask counts of one parent task.
type SubtaskProgress struct {
	Total int
	Done  int
}

type parentCountRow struct {
	ParentID uuid.UUID
	Total    int
}

// SubtaskProgress returns, for each given parent ID, how many subtasks it
// has and how many of them are done (sitting in a list named in
// models.DoneListNames). Parents without subtasks are absent from the map.
func (r *taskRepository) SubtaskProgress(parentIDs []uuid.UUID) (map[uuid.UUID]SubtaskProgress, error) {
	return subtaskProgress(r.db, parentIDs)
}

func subtaskProgress(db *gorm.DB, parentIDs []uuid.UUID) (map[uuid.UUID]SubtaskProgress, error) {
	progress := make(map[uuid.UUID]SubtaskProgress, len(parentIDs))
	if len(parentIDs) == 0 {
		return progress, nil
	}

	var totals []parentCountRow
	err := db.Model(&models.Task{}).
		Select("parent_id, COUNT(*) as total").
		Where("parent_id IN ?", parentIDs).
		Group("parent_id").
		Scan(&totals).Error
	if err != nil {
		return nil, err
	}
	for _, row := range totals {
		p := progress[row.ParentID]
		p.Total = row.Total
		progress[row.ParentID] = p
	}

	var dones []parentCountRow
	err = db.Model(&models.Task{}).
		Select("tasks.parent_id as parent_id, COUNT(*) as total").
		Joins("JOIN lists ON lists.id = tasks.list_id").
		Where("tasks.parent_id IN ?", parentIDs).
		Where("lists.name IN ?", models.DoneListNames).
		Group("tasks.parent_id").
		Scan(&dones).Error
	if err != nil {
		return nil, err
	}
	for _, row := range dones {
		p := progress[row.ParentID]
		p.Done = row.Total
		progress[row.ParentID] = p
	}

	return progress, nil
}

// FillSubtaskProgress fills the transient SubtaskTotalCount/SubtaskDoneCount
// fields of the given tasks with two grouped queries (no N+1).
func FillSubtaskProgress(db *gorm.DB, tasks []*models.Task) error {
	ids := make([]uuid.UUID, 0, len(tasks))
	for _, t := range tasks {
		if t != nil {
			ids = append(ids, t.ID)
		}
	}
	progress, err := subtaskProgress(db, ids)
	if err != nil {
		return err
	}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		if p, ok := progress[t.ID]; ok {
			t.SubtaskTotalCount = p.Total
			t.SubtaskDoneCount = p.Done
		}
	}
	return nil
}

// DetachSubtasks turns every subtask of the given parent into a top-level
// task (parent_id = NULL). Used before deleting a parent so its subtasks
// are not orphaned.
func (r *taskRepository) DetachSubtasks(parentID uuid.UUID) error {
	return r.db.Model(&models.Task{}).
		Where("parent_id = ?", parentID).
		Update("parent_id", nil).Error
}

func (r *taskRepository) BoardIDOfTask(taskID uuid.UUID) (uuid.UUID, error) {
	var row struct {
		BoardID uuid.UUID
	}
	err := r.db.Model(&models.Task{}).
		Select("lists.board_id").
		Joins("JOIN lists ON lists.id = tasks.list_id").
		Where("tasks.id = ?", taskID).
		Scan(&row).Error
	return row.BoardID, err
}

func (r *taskRepository) BoardIDOfList(listID uuid.UUID) (uuid.UUID, error) {
	var list models.List
	if err := r.db.Select("board_id").First(&list, "id = ?", listID).Error; err != nil {
		return uuid.Nil, err
	}
	return list.BoardID, nil
}

func (r *taskRepository) GetMaxPosition(listID uuid.UUID) (int, error) {
	var maxPos int
	err := r.db.Model(&models.Task{}).
		Where("list_id = ?", listID).
		Select("COALESCE(MAX(position), 0)").
		Scan(&maxPos).Error
	return maxPos, err
}

func (r *taskRepository) UpdatePositions(listID uuid.UUID, positions map[uuid.UUID]int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for taskID, pos := range positions {
			if err := tx.Model(&models.Task{}).
				Where("id = ? AND list_id = ?", taskID, listID).
				Update("position", pos).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *taskRepository) MoveTask(taskID, newListID uuid.UUID, newPosition int) error {
	return r.db.Model(&models.Task{}).
		Where("id = ?", taskID).
		Updates(map[string]interface{}{
			"list_id":  newListID,
			"position": newPosition,
		}).Error
}

func (r *taskRepository) AddAssignee(taskID, userID uuid.UUID) error {
	assignee := models.TaskAssignee{
		TaskID: taskID,
		UserID: userID,
	}
	return r.db.Create(&assignee).Error
}

func (r *taskRepository) RemoveAssignee(taskID, userID uuid.UUID) error {
	return r.db.Delete(&models.TaskAssignee{}, "task_id = ? AND user_id = ?", taskID, userID).Error
}

func (r *taskRepository) AddLabel(taskID, labelID uuid.UUID) error {
	label := models.TaskLabel{
		TaskID:  taskID,
		LabelID: labelID,
	}
	return r.db.Create(&label).Error
}

func (r *taskRepository) RemoveLabel(taskID, labelID uuid.UUID) error {
	return r.db.Delete(&models.TaskLabel{}, "task_id = ? AND label_id = ?", taskID, labelID).Error
}

func (r *taskRepository) Search(query string, projectID uuid.UUID, page, limit int) ([]models.Task, int64, error) {
	var tasks []models.Task
	var total int64

	offset := (page - 1) * limit

	baseQuery := r.db.Model(&models.Task{}).
		Joins("JOIN lists ON lists.id = tasks.list_id").
		Joins("JOIN boards ON boards.id = lists.board_id").
		Where("boards.project_id = ?", projectID).
		Where("tasks.title ILIKE ? OR tasks.description ILIKE ?", "%"+query+"%", "%"+query+"%")

	err := baseQuery.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.Preload("Assignees").Preload("Labels").
		Joins("JOIN lists ON lists.id = tasks.list_id").
		Joins("JOIN boards ON boards.id = lists.board_id").
		Where("boards.project_id = ?", projectID).
		Where("tasks.title ILIKE ? OR tasks.description ILIKE ?", "%"+query+"%", "%"+query+"%").
		Offset(offset).Limit(limit).
		Find(&tasks).Error

	return tasks, total, err
}

func (r *taskRepository) GetTaskStatsByUser(userID uuid.UUID) (map[string]int, error) {
	stats := map[string]int{
		"todo":        0,
		"in_progress": 0,
		"done":        0,
	}

	type Result struct {
		ListName string
		Count    int
	}

	var results []Result

	// Count the same universe the board displays: top-level tasks only
	// (subtasks live inside their parent). DISTINCT guards against the
	// project_members join multiplying rows for the same task.
	err := r.db.Model(&models.Task{}).
		Select("lists.name as list_name, COUNT(DISTINCT tasks.id) as count").
		Joins("JOIN lists ON lists.id = tasks.list_id").
		Joins("JOIN boards ON boards.id = lists.board_id").
		Joins("JOIN projects ON projects.id = boards.project_id").
		Joins("JOIN project_members ON project_members.project_id = projects.id").
		Where("project_members.user_id = ? OR projects.owner_id = ?", userID, userID).
		Where("tasks.parent_id IS NULL").
		Group("lists.name").
		Scan(&results).Error

	if err != nil {
		return stats, err
	}

	for _, r := range results {
		switch r.ListName {
		case "To Do", "A Fazer", "A fazer":
			stats["todo"] += r.Count
		case "In Progress", "Em Progresso", "Doing", "Fazendo", "Revisao", "Em Revisao", "Revisão", "Em Revisão":
			stats["in_progress"] += r.Count
		case "Done", "Concluído", "Concluido", "Feito":
			stats["done"] += r.Count
		}
	}

	return stats, nil
}

func (r *taskRepository) GetWeeklyCompletedTasks(userID uuid.UUID) ([]int, error) {
	weeklyData := make([]int, 7)

	for i := 6; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i)
		startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
		endOfDay := startOfDay.AddDate(0, 0, 1)

		var count int64
		err := r.db.Model(&models.Task{}).
			Distinct("tasks.id").
			Joins("JOIN lists ON lists.id = tasks.list_id").
			Joins("JOIN boards ON boards.id = lists.board_id").
			Joins("JOIN projects ON projects.id = boards.project_id").
			Joins("JOIN project_members ON project_members.project_id = projects.id").
			Where("(project_members.user_id = ? OR projects.owner_id = ?)", userID, userID).
			Where("tasks.parent_id IS NULL").
			Where("lists.name IN ?", []string{"Done", "Concluído", "Concluido", "Feito"}).
			Where("tasks.updated_at >= ? AND tasks.updated_at < ?", startOfDay, endOfDay).
			Count(&count).Error

		if err != nil {
			return weeklyData, err
		}

		weeklyData[6-i] = int(count)
	}

	return weeklyData, nil
}
