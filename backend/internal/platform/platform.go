// Package platform holds shared errors and pagination helpers.
package platform

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Message }

func Err(status int, code, msg string) *APIError {
	return &APIError{Status: status, Code: code, Message: msg}
}
func BadRequest(msg string) *APIError { return Err(http.StatusBadRequest, "bad_request", msg) }
func Unauthorized(msg string) *APIError {
	if msg == "" {
		msg = "Bạn cần đăng nhập"
	}
	return Err(http.StatusUnauthorized, "unauthorized", msg)
}
func Forbidden(msg string) *APIError {
	if msg == "" {
		msg = "Bạn không có quyền thực hiện thao tác này"
	}
	return Err(http.StatusForbidden, "forbidden", msg)
}
func NotFound(msg string) *APIError {
	if msg == "" {
		msg = "Không tìm thấy dữ liệu"
	}
	return Err(http.StatusNotFound, "not_found", msg)
}
func Conflict(msg string) *APIError { return Err(http.StatusConflict, "conflict", msg) }
func Unprocessable(msg string) *APIError {
	return Err(http.StatusUnprocessableEntity, "unprocessable", msg)
}

func AsAPIError(err error) *APIError {
	var ae *APIError
	if errors.As(err, &ae) {
		return ae
	}
	return Err(http.StatusInternalServerError, "internal_error", "Đã xảy ra lỗi, vui lòng thử lại")
}

// Pagination parses ?page=&page_size= with sane bounds.
func Pagination(pageStr, sizeStr string) (page, size, offset int) {
	page, _ = strconv.Atoi(pageStr)
	size, _ = strconv.Atoi(sizeStr)
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	return page, size, (page - 1) * size
}

func Money(v int64) string { return fmt.Sprintf("%d", v) }
