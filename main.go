package main

import (
	"assignment/handler"
	"assignment/logger"
	"assignment/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	//logger custom
	log := logger.NewLogger()

	userRepo := repository.NewInMemoryUserRepository()

	// handler dengan dependency injection
	userHandler := handler.NewUserHandler(userRepo, log)

	r.POST("/users", userHandler.CreateUser)
	r.GET("/users/:id", userHandler.GetUser)

	r.Run(":8080")
}
