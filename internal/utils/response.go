package utils

import "github.com/gin-gonic/gin"

// ErrorDetail represents error details
type ErrorDetail map[string]interface{}

// ErrorResponseBody represents the error response structure
type ErrorResponseBody struct {
	Error struct {
		Code    string      `json:"code"`
		Message string      `json:"message"`
		Details ErrorDetail `json:"details,omitempty"`
	} `json:"error"`
}

// ErrorResponse creates a standardized error response
func ErrorResponse(code, message string, details ErrorDetail) ErrorResponseBody {
	var resp ErrorResponseBody
	resp.Error.Code = code
	resp.Error.Message = message
	resp.Error.Details = details
	return resp
}

// SuccessResponse creates a standardized success response
func SuccessResponse(data interface{}) gin.H {
	return gin.H{
		"data": data,
	}
}

// PaginatedResponse creates a paginated response
func PaginatedResponse(data interface{}, page, pageSize, total int64) gin.H {
	return gin.H{
		"data": data,
		"pagination": gin.H{
			"page":       page,
			"page_size":  pageSize,
			"total":      total,
			"total_pages": (total + pageSize - 1) / pageSize,
		},
	}
}

