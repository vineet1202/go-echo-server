package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/vineet1202/go-echo-server/controllers"
)

var RegisterPostRoutes = func(e *echo.Echo) {
	e.GET("/posts", controllers.GetPosts)
	e.GET("/post/:id", controllers.GetPostById)
	e.POST("/post", controllers.CreatePost)
	e.PUT("/post/:id", controllers.UpdatePost)
	e.DELETE("/post/:id", controllers.DeletePost)
}

