package services

import "finalProject/internal/models"

func NewPagination(page, limit, total int) models.Pagination {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return models.Pagination{
		Page:   page,
		Limit:  limit,
		Total:  total,
		Offset: (page - 1) * limit,
	}
}
