package main

import (
	"log"
	"todo-api/handler"
	"todo-api/store"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := store.InitDb("todos.db")

	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	taskStore := store.NewTaskStore(db)
	handler := handler.NewTaskHandler(taskStore)

	r := gin.Default()
	api := r.Group("/api/v1")

	api.GET("/tasks", handler.List)
	api.GET("/tasks/:id", handler.Get)
	api.POST("/tasks", handler.Create)
	api.PUT("/tasks/:id", handler.Update)
	api.DELETE("/tasks/:id", handler.Delete)

	r.Run(":8000")
}
