package handlers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "github.com/example/article_service/database"
    "github.com/example/article_service/models"
    "github.com/example/article_service/utils"
)

// allowed statuses
var allowedStatuses = map[string]bool{
    "publish": true,
    "draft":   true,
    "thrash":  true,
}

type PostRequest struct {
    Title    string `json:"title" validate:"required,min=20"`
    Content  string `json:"content" validate:"required,min=200"`
    Category string `json:"category" validate:"required,min=3"`
    Status   string `json:"status" validate:"required,oneof=publish draft thrash"`
}

func CreateArticle(c *gin.Context) {
    var req PostRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := utils.Validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    post := models.Post{
        Title:    req.Title,
        Content:  req.Content,
        Category: req.Category,
        Status:   req.Status,
    }

    if err := database.DB.Create(&post).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create post"})
        return
    }

    c.JSON(http.StatusCreated, post)
}

func ListArticles(c *gin.Context) {
    limitStr := c.Param("limit")
    offsetStr := c.Param("offset")

    limit, err := strconv.Atoi(limitStr)
    if err != nil || limit <= 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a positive integer"})
        return
    }
    offset, err := strconv.Atoi(offsetStr)
    if err != nil || offset < 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "offset must be a non-negative integer"})
        return
    }

    var posts []models.Post
    if err := database.DB.Limit(limit).Offset(offset).Find(&posts).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch posts"})
        return
    }

    c.JSON(http.StatusOK, posts)
}

func GetArticle(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.Atoi(idStr)
    if err != nil || id <= 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a positive integer"})
        return
    }

    var post models.Post
    if err := database.DB.First(&post, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
        return
    }

    c.JSON(http.StatusOK, post)
}

func UpdateArticle(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.Atoi(idStr)
    if err != nil || id <= 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a positive integer"})
        return
    }

    var req PostRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := utils.Validate.Struct(req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    var post models.Post
    if err := database.DB.First(&post, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
        return
    }

    post.Title = req.Title
    post.Content = req.Content
    post.Category = req.Category
    post.Status = req.Status

    if err := database.DB.Save(&post).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update post"})
        return
    }

    c.JSON(http.StatusOK, post)
}

func DeleteArticle(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.Atoi(idStr)
    if err != nil || id <= 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a positive integer"})
        return
    }

    if err := database.DB.Delete(&models.Post{}, id).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete post"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"result": "deleted"})
}
