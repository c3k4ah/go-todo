package routes

import (
	"github.com/c3k4ah/go-todo/pkg/controllers"
	"github.com/gin-gonic/gin"
)

var TodoRoutes = func(r *gin.RouterGroup) {
	r.POST("/todo", controllers.CreateTask)
	r.GET("/todo/:id", controllers.GetTaskById)
	r.GET("/todos", controllers.GetAllTasks)
	r.PUT("/todo/:id", controllers.UpdateTask)
	r.DELETE("/todo/:id", controllers.DeleteTask)

}
