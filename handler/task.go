package handler

import (
	"net/http"
	"strconv"
	"todo-api/store"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	store *store.TaskStore
}

func NewTaskHandler(store *store.TaskStore) *TaskHandler {
	return &TaskHandler{store: store}
}

func (h *TaskHandler) List(c *gin.Context) {
	tasks, err := h.store.List()

	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func (h *TaskHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": "invalid id"},
		)
		return
	}

	task, err := h.store.Get(id)

	if err != nil {
		c.JSON(
			http.StatusNotFound,
			gin.H{"error": "task not found"},
		)
		return
	}

	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) Create(c *gin.Context) {
	var body struct {
		Title string `json:"title" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": "title is required"},
		)
		return
	}

	task, err := h.store.Create(body.Title)

	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": "invalid id"},
		)
		return
	}

	var body struct {
		Title string `json:"title" binding:"required"`
		Done  bool   `json:"done"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": "title is required"},
		)
		return
	}

	task, err := h.store.Update(id, body.Title, body.Done)

	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": "invalid id"},
		)
		return
	}

	if err := h.store.Delete(id); err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.Status(http.StatusNoContent)
}
