package controller

import (
	"net/http"

	"github.com/V-gillet/backend/internal/guard"
	"github.com/V-gillet/backend/internal/guard/role"
	"github.com/gin-gonic/gin"
)

func (c *BaseController) HelloWorld(ctx *gin.Context) {
	tokenString := ctx.GetHeader("Authorization")
	if err := guard.CheckAuthorization(&tokenString, role.Role{"ROLE_USER"}); err != nil {
		ctx.JSON(http.StatusUnauthorized, c.CreateMessage(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, c.CreateMessage("Hello, World!"))
}
