package helpers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func Response(c *gin.Context, httpStatus int, status bool, message string, data interface{}) {
	c.JSON(httpStatus, APIResponse{
		Status:  status,
		Message: message,
		Data:    data,
	})
}

func Success(c *gin.Context, message string, data interface{}) {
	Response(c, http.StatusOK, true, message, data)
}

func Created(c *gin.Context, message string, data interface{}) {
	Response(c, http.StatusCreated, true, message, data)
}

func BadRequest(c *gin.Context, message string, data interface{}) {
	Response(c, http.StatusBadRequest, false, message, data)
}

func Unauthorized(c *gin.Context, message string, data interface{}) {
	Response(c, http.StatusUnauthorized, false, message, data)
}

func Forbidden(c *gin.Context, message string, data interface{}) {
	Response(c, http.StatusForbidden, false, message, data)
}

func NotFound(c *gin.Context, message string, data interface{}) {
	Response(c, http.StatusNotFound, false, message, data)
}

func Conflict(c *gin.Context, message string, data interface{}) {
	Response(c, http.StatusConflict, false, message, data)
}

func ServerError(c *gin.Context, message string, data interface{}) {
	Response(c, http.StatusInternalServerError, false, message, data)
}
