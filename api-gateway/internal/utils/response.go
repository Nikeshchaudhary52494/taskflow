package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func SendSuccess(c *gin.Context, code int, data interface{}) {
	c.JSON(code, APIResponse{
		Success: true,
		Data:    data,
	})
}

func SendError(c *gin.Context, code int, err string) {
	c.JSON(code, APIResponse{
		Success: false,
		Error:   err,
	})
}

func MapGRPCErrToHTTP(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	if !ok {
		SendError(c, http.StatusInternalServerError, "Internal server error")
		return
	}

	var httpCode int
	var message string

	switch st.Code() {
	case codes.NotFound:
		httpCode = http.StatusNotFound
		message = st.Message()
	case codes.InvalidArgument:
		httpCode = http.StatusBadRequest
		message = st.Message()
	case codes.AlreadyExists:
		httpCode = http.StatusConflict
		message = st.Message()
	case codes.PermissionDenied:
		httpCode = http.StatusForbidden
		message = "Permission denied"
	case codes.Unauthenticated:
		httpCode = http.StatusUnauthorized
		message = "Unauthenticated"
	case codes.DeadlineExceeded:
		httpCode = http.StatusGatewayTimeout
		message = "Service timeout"
	default:
		httpCode = http.StatusInternalServerError
		message = "Internal server error"
	}

	SendError(c, httpCode, message)
}
