package main

import (
    "github.com/gin-gonic/gin"
    "github.com/example/article_service/config"
    "github.com/example/article_service/database"
    "github.com/example/article_service/handlers"
)

func main() {
    dsn := config.GetDSN()
    database.Connect(dsn)

    r := gin.Default()

    r.POST("/article/", handlers.CreateArticle)
    r.GET("/article/:id", handlers.GetArticle)
    r.PUT("/article/:id", handlers.UpdateArticle)
    r.PATCH("/article/:id", handlers.UpdateArticle)
    r.DELETE("/article/:id", handlers.DeleteArticle)
    r.GET("/articles/:limit/:offset", handlers.ListArticles)

    r.Run(":3000")
}
