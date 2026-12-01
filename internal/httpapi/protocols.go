package httpapi

import (
	"github.com/ericsj/tasks-api/internal/domain"
)

type ListResponseBody struct {
	Data []domain.Task `json:"data"`
	NextCursor *string `json:"nextCursor"`
}
