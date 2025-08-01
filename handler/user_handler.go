package handler

import (
	"assignment/logger"
	"assignment/model"
	"assignment/repository"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	Repo   repository.UserRepository
	Logger logger.Logger
}

func NewUserHandler(repo repository.UserRepository, logger logger.Logger) *UserHandler {
	return &UserHandler{
		Repo:   repo,
		Logger: logger,
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		h.Logger.Error("Invalid input", map[string]interface{}{"error": err.Error()})
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if err := h.Repo.Create(&user); err != nil {
		if err == repository.ErrUserExists {
			h.Logger.Error("User already exists", map[string]interface{}{"id": user.ID})
			c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
			return
		}
		h.Logger.Error("Internal server error", map[string]interface{}{"error": err.Error()})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")
	user, err := h.Repo.GetByID(id)
	if err != nil {
		if err == repository.ErrUserNotFound {
			h.Logger.Error("User not found", map[string]interface{}{"id": id})
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		h.Logger.Error("Internal server error", map[string]interface{}{"error": err.Error()})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, user)
}
