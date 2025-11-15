package api

import (
	"DaOwl/api/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	v1 := r.Group("/tasks")
	{
		v1.GET("/", handlers.GetTasks)
		v1.GET("/:id", handlers.GetTaskByID)
		v1.POST("/", handlers.CreateTask)
		v1.PUT("/:id", handlers.UpdateTask)
		v1.DELETE("/:id", handlers.DeleteTask)
	}
}
