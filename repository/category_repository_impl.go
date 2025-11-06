package repository

import (
	"context"
	"database/sql"
	"errors"
	"go-restfullapi/halper"
	"go-restfullapi/model/domain"

	_ "github.com/go-sql-driver/mysql"
)

type CategoryRepositoryImpl struct {
}

func NewCategoryRepository() *CategoryRepositoryImpl{
	return &CategoryRepositoryImpl{}
}

func (repository *CategoryRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	SQL := "insert into catagory (name) values (?)"
	result, err := tx.ExecContext(ctx, SQL, category.Name)
	halper.Panic(err)

	id, err := result.LastInsertId()
	halper.Panic(err)
	category.Id = int(id)
	return category

}
func (repository *CategoryRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	SQL := "update catagory set name = ? where id = ?"
	_, err := tx.ExecContext(ctx, SQL, category.Name, category.Id)
	halper.Panic(err)
	return category
}
func (repository *CategoryRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, category domain.Category) {
	SQL := "delete from catagory where id = ?"
	_, err := tx.ExecContext(ctx, SQL, category.Id)
	halper.Panic(err)
}
func (repository *CategoryRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, categoryId int) (domain.Category, error) {
	SQL := "select id, name from catagory where id = ?"
	rows, err := tx.QueryContext(ctx, SQL, categoryId)
	halper.Panic(err)
	defer rows.Close()
	category := domain.Category{}
	if rows.Next() {
		err := rows.Scan(&category.Id, &category.Name)
		halper.Panic(err)
		return category, nil
	} else {
		return category, errors.New("category not found")
	}
}
func (repository *CategoryRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) []domain.Category {
	SQL := "select id, name from catagory"
	rows, err := tx.QueryContext(ctx, SQL)
	halper.Panic(err)
	defer rows.Close()
	var categories []domain.Category
	for rows.Next() {
		category := domain.Category{}
		err := rows.Scan(&category.Id, &category.Name)
		halper.Panic(err)
		categories = append(categories, category)
	}
	return categories
}