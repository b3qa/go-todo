package pkg

import (
	"net/http"
	"strings"
	"todo-api/constants"

	"github.com/gin-gonic/gin"
)

type ApiResponse[T any] struct {
	ResponseCode    string `json:"code"`
	ResponseMessage string `json:"message"`
	Data            T      `json:"data,omitempty"`
}

type PaginatedApiResponse[T any] struct {
	ApiResponse[T]
	Page int `json:"page"`
	Rows int `json:"rows"`
}

func Null() interface{} {
	return nil
}

func BuildResponse[T any](status string, message string, data T) ApiResponse[T] {
	return ApiResponse[T]{
		ResponseCode:    status,
		ResponseMessage: message,
		Data:            data,
	}
}

func BuildResponseFromResponseStatus[T any](responseStatus constants.ResponseStatus, data T) ApiResponse[T] {
	return BuildResponse(responseStatus.GetResponseStatus(), responseStatus.GetResponseMessage(), data)
}

func BuildPaginatedResponse[T any](ctx *gin.Context, page int, rows int, data T) {
	apiResponse := BuildResponseFromResponseStatus(constants.Success, data)
	rs := PaginatedApiResponse[T]{
		ApiResponse: apiResponse,
		Page:        page,
		Rows:        rows,
	}

	ctx.JSON(http.StatusOK, rs)
}

func BuildSuccess[T any](data T, ctx *gin.Context) {
	ctx.JSON(http.StatusOK, BuildResponseFromResponseStatus(constants.Success, data))
}

func BuildErrorResponse(err error, ctx *gin.Context) {
	errorMsg := strings.Split(err.Error(), ":")

	switch errorMsg[0] {
	case constants.DataNotFound.GetResponseStatus():
		ctx.AbortWithStatusJSON(http.StatusNotFound, BuildResponse(errorMsg[0], errorMsg[1], Null()))
	case constants.InvalidRequest.GetResponseStatus():
		ctx.AbortWithStatusJSON(http.StatusBadRequest, BuildResponse(errorMsg[0], errorMsg[1], Null()))
	case constants.Unauthorized.GetResponseStatus():
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, BuildResponse(errorMsg[0], errorMsg[1], Null()))
	default:
		ctx.AbortWithStatusJSON(http.StatusInternalServerError,
			BuildResponseFromResponseStatus(constants.UnknownError, Null()))
	}
}
