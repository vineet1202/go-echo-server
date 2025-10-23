package controllers

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/vineet1202/go-echo-server/models"
)

type UpdatePosts struct {
	Author      *string `json:"author"`
	Description *string `json:"description"`
}

var Post models.Post

func GetPosts(c echo.Context) error {
	posts := models.GetAllPosts()
	return c.JSON(http.StatusOK, posts)
}

func GetPostById(c echo.Context) error {
	id := c.Param("id")
	Id, err := strconv.Atoi(id)
	if err!= nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error" : "invalid id"})
	}
	post, result := models.GetPostById(Id)
	if result.Error != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error" : "id not found"})
	}
	return c.JSON(http.StatusOK, post)
}

func CreatePost(c echo.Context) error {
	post := models.Post{}

	if err := c.Bind(&post); err!=nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error" : err.Error(),
		})
	}

	p := post.CreatePost()
	return c.JSON(http.StatusOK, p)
}

func DeletePost(c echo.Context) error {
	id := c.Param("id")
	Id, err := strconv.Atoi(id)
	if err!=nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error" : "invalid id"})
	}
	post, result := models.DeletePost(Id)
	if result.Error!=nil{
		return c.JSON(http.StatusBadRequest, map[string]string{"error" : "id not found"})
	}
	return c.JSON(http.StatusOK, map[string]any{
		"msg" : "Post deleted",
		"Post" : post,
	})
}

func UpdatePost(c echo.Context) error {
	var req UpdatePosts
	if err:= c.Bind(&req); err!=nil {
		return c.JSON(http.StatusBadRequest, map[string]string {
			"error" : err.Error(),
		})
	}
	id := c.Param("id")
	Id, err := strconv.Atoi(id)
	if err!=nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error" : "invalid id"})
	}
	post , result := models.GetPostById(Id)
	if result.Error!=nil{
		return c.JSON(http.StatusBadRequest, map[string]string{"error" : "Post not found"})
	}
	
	if req.Author != nil{
		post.Author = *req.Author
	}
	if req.Description != nil {
		post.Description = *req.Description
	}
	models.DB.Save(&post)
	return c.JSON(http.StatusOK, map[string]any{
		"msg" : "Book updated",
		"post" : post,
	})
}