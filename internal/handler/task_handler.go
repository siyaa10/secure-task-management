package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"secure-task-management/ent"
	"secure-task-management/internal/service"
)

type TaskHandler struct {
	taskService *service.TaskService
}

type TaskResponse struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedBy   int       `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

func toTaskResponse(t *ent.Task) TaskResponse {
	createdBy := 0
	if t.Edges.Creator != nil {
		createdBy = t.Edges.Creator.ID
	}
	return TaskResponse{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Status:      string(t.Status),
		CreatedBy:   createdBy,
		CreatedAt:   t.CreatedAt,
	}
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

func (h *TaskHandler) Create(c *gin.Context) {
	var input service.TaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}
	if input.Title == "" {
		c.JSON(400, gin.H{"error": "Title is required"})
		return
	}
	userID := c.GetInt("user_id")
	result, err := h.taskService.Create(c.Request.Context(), input, userID)
	if err != nil {
		h.handleTaskError(c, err)
		return
	}
	c.JSON(http.StatusCreated, TaskResponse{
		ID: result.ID, Title: result.Title,
		Description: result.Description, Status: string(result.Status),
		CreatedBy: userID, CreatedAt: result.CreatedAt,
	})
}

func (h *TaskHandler) GetAll(c *gin.Context) {
	result, err := h.taskService.GetAll(
		c.Request.Context(), c.GetInt("user_id"), c.GetString("role"),
	)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not retrieve tasks"})
		return
	}
	responses := make([]TaskResponse, 0, len(result))
	for _, t := range result {
		responses = append(responses, toTaskResponse(t))
	}
	c.JSON(200, responses)
}

func (h *TaskHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(400, gin.H{"error": "Invalid task ID"})
		return
	}
	result, err := h.taskService.GetByID(
		c.Request.Context(), id, c.GetInt("user_id"), c.GetString("role"),
	)
	if err != nil {
		h.handleTaskError(c, err)
		return
	}
	c.JSON(200, toTaskResponse(result))
}

func (h *TaskHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(400, gin.H{"error": "Invalid task ID"})
		return
	}
	var input service.TaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}
	result, err := h.taskService.Update(
		c.Request.Context(), id, input,
		c.GetInt("user_id"), c.GetString("role"),
	)
	if err != nil {
		h.handleTaskError(c, err)
		return
	}
	updated, err := h.taskService.GetByID(
		c.Request.Context(), id, c.GetInt("user_id"), c.GetString("role"),
	)
	if err != nil {
		h.handleTaskError(c, err)
		return
	}
	_ = result
	c.JSON(200, toTaskResponse(updated))
}

func (h *TaskHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(400, gin.H{"error": "Invalid task ID"})
		return
	}
	if err := h.taskService.Delete(
		c.Request.Context(), id, c.GetInt("user_id"), c.GetString("role"),
	); err != nil {
		h.handleTaskError(c, err)
		return
	}
	c.JSON(200, gin.H{"message": "Task deleted successfully"})
}

func (h *TaskHandler) handleTaskError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrTaskNotFound):
		c.JSON(404, gin.H{"error": "Task not found"})
	case errors.Is(err, service.ErrAccessDenied):
		c.JSON(403, gin.H{"error": "You are not allowed to access this task"})
	case errors.Is(err, service.ErrInvalidTaskStatus):
		c.JSON(400, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrInvalidTaskTitle):
		c.JSON(400, gin.H{"error": err.Error()})
	default:
		c.JSON(500, gin.H{"error": "Task operation failed"})
	}
}
