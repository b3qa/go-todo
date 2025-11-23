package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"todo-api/constants"
	"todo-api/dto"
	"todo-api/ent"
	"todo-api/pkg"
	"todo-api/services"

	"github.com/gin-gonic/gin"
)

type TodoController struct{}

var todoService = new(services.TodoService)

func (c TodoController) GetAllTodosOfUserController(ctx *gin.Context) {
	userID := ctx.GetInt("userID")

	rs, err := todoService.GetAllTodosOfUser(userID)
	if err != nil {
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	pkg.BuildSuccess(rs, ctx)
}

func (c TodoController) GetTodoByIDController(ctx *gin.Context) {
	todoID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		err = pkg.FormatError(constants.InvalidRequest,
			fmt.Sprintf("Malformed URL. ID in todos/:id must be an integer. value: %s", ctx.Param("id")))
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	if !todoService.ValidateOwner(ctx.GetInt("userID"), todoID) {
		err = pkg.FormatError(constants.Unauthorized, "Only owner can see TODO")
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	rs, err := todoService.GetTodoByID(todoID)
	if err != nil {
		if errors.Is(err, &ent.NotFoundError{}) {
			err = pkg.FormatError(constants.DataNotFound, "TODO not found")
		}

		pkg.BuildErrorResponse(err, ctx)
		return
	}

	pkg.BuildSuccess(rs, ctx)
}

func (c TodoController) AddTodoController(ctx *gin.Context) {
	var rq dto.CreateTodoRequest

	if err := ctx.ShouldBindJSON(&rq); err != nil {
		err = pkg.FormatError(constants.InvalidRequest)
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	userID := ctx.GetInt("userID")

	rs, err := todoService.AddTodo(userID, rq)
	if err != nil {
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	pkg.BuildSuccess(rs, ctx)
}

func (c TodoController) UpdateTodoController(ctx *gin.Context) {
	var rq dto.UpdateTodoRequest

	todoID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		err = pkg.FormatError(constants.InvalidRequest,
			fmt.Sprintf("Malformed URL. ID in todos/:id must be an integer. value: %s", ctx.Param("id")))
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	if err := ctx.ShouldBindJSON(&rq); err != nil {
		err = pkg.FormatError(constants.InvalidRequest)
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	userID := ctx.GetInt("userID")

	if !todoService.ValidateOwner(userID, todoID) {
		err = pkg.FormatError(constants.Unauthorized, "Only owner can update TODO")
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	t, err := todoService.UpdateTodo(userID, todoID, rq)
	if err != nil {
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	pkg.BuildSuccess(t, ctx)
}

func (c TodoController) DeleteTodoController(ctx *gin.Context) {
	todoID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		err = pkg.FormatError(constants.InvalidRequest,
			fmt.Sprintf("Malformed URL. ID in todos/:id must be an integer. value: %s", ctx.Param("id")))
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	if !todoService.ValidateOwner(ctx.GetInt("userID"), todoID) {
		err = pkg.FormatError(constants.Unauthorized, "Only owner can delete TODO")
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	if err := todoService.DeleteTodo(todoID); err != nil {
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	ctx.AbortWithStatus(http.StatusNoContent)
}

func (c TodoController) ToggleCompletedController(ctx *gin.Context) {
	todoID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		err = pkg.FormatError(constants.InvalidRequest,
			fmt.Sprintf("Malformed URL. ID in todos/:id must be an integer. value: %s", ctx.Param("id")))
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	if !todoService.ValidateOwner(ctx.GetInt("userID"), todoID) {
		err = pkg.FormatError(constants.Unauthorized, "Only owner can change TODO status")
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	if err := todoService.ToggleCompleted(todoID); err != nil {
		pkg.BuildErrorResponse(err, ctx)
		return
	}

	ctx.AbortWithStatus(http.StatusNoContent)
}
