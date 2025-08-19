package repository

import (
	"context"
	"database/sql"
	"restful_api/model/domain"
)

//note param 1 dan 2 wajib pake context dan transactional

type CategoryRepository interface {
	Save(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category
	Update(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category
	Delete(ctx context.Context, tx *sql.Tx, category domain.Category)
	FindById(ctx context.Context, tx *sql.Tx, categoryId int32) (domain.Category, error)
	FindAll(ctx context.Context, tx *sql.Tx) []domain.Category
}