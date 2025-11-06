package controller

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BaseController struct {
	DB *gorm.DB
}

type DefaultMessage struct {
	Message string `json:"message"`
}

func NewBaseController(db *gorm.DB) *BaseController {
	return &BaseController{
		DB: db,
	}
}

func (c *BaseController) CreateMessage(message string) DefaultMessage {
	return DefaultMessage{
		Message: message,
	}
}

func (c *BaseController) HealthCheck(ctx *gin.Context) {
	ctx.JSON(200, c.CreateMessage("I'm alive"))
}
