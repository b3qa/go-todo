package controller

import (
	"log"
	"net/http"
	"todo-api/constants"
	"todo-api/dto"
	"todo-api/pkg"
	"todo-api/services"

	"github.com/gin-gonic/gin"
)

type AuthController struct{}

var authService = new(services.AuthService)

func (c AuthController) LoginController(ctx *gin.Context) {
	var rq dto.AuthRequest

	if err := ctx.ShouldBindJSON(&rq); err != nil {
		err = pkg.FormatError(constants.InvalidRequest)
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	rs, err := authService.Login(rq)
	if err != nil {
		log.Println(err)
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	pkg.BuildSuccess(rs, ctx)
}

func (c AuthController) RegisterController(ctx *gin.Context) {
	var rq dto.AuthRequest

	if err := ctx.ShouldBindJSON(&rq); err != nil {
		err = pkg.FormatError(constants.InvalidRequest)
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	if err := authService.Register(rq); err != nil {
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	ctx.JSON(http.StatusCreated, pkg.BuildResponseFromResponseStatus(constants.Success, pkg.Null()))
}

func (c AuthController) LogoutController(ctx *gin.Context) {
	ctx.AbortWithStatus(http.StatusNoContent)
}
