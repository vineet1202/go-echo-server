package models

import (
	"github.com/vineet1202/go-echo-server/config"
	"gorm.io/gorm"
)

var DB *gorm.DB

type Post struct {
	gorm.Model
	Author string `json:"author"`
	Description string `json:"description"`
}

func init(){
	DB = config.Connect()
	DB.AutoMigrate(&Post{})
}

func (p *Post) CreatePost() *Post{
	DB.Create(&p)
	return p
}

func GetAllPosts() []Post {
	var posts []Post
	DB.Find(&posts)
	return posts
}

func GetPostById(id int) (*Post, *gorm.DB) {
	var post Post
	result := DB.First(&post, id)
	return &post, result
}

func DeletePost(id int)( Post, *gorm.DB ){
	var post Post 
	result := DB.Where("ID=?", id).Delete(&post)
	return post, result
}


