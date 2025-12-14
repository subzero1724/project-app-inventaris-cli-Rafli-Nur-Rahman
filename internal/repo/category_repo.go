package repository

import (
	"Inventaris/internal/models"
	"database/sql"
)

type CategoryRepository struct {
	DB *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{DB: db}
}

func (r *CategoryRepository) Create(c models.Category) error {
	_, err := r.DB.Exec(
		"INSERT INTO categories(name, description) VALUES($1,$2)",
		c.Name, c.Description,
	)
	return err
}

func (r *CategoryRepository) FindAll() ([]models.Category, error) {
	rows, err := r.DB.Query("SELECT id,name,description FROM categories")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Category
	for rows.Next() {
		var c models.Category
		rows.Scan(&c.ID, &c.Name, &c.Description)
		result = append(result, c)
	}
	return result, nil
}

func (r *CategoryRepository) FindByID(id int) (models.Category, error) {
	var c models.Category
	err := r.DB.QueryRow(
		"SELECT id,name,description FROM categories WHERE id=$1", id,
	).Scan(&c.ID, &c.Name, &c.Description)
	return c, err
}

func (r *CategoryRepository) Update(c models.Category) error {
	_, err := r.DB.Exec(
		"UPDATE categories SET name=$1, description=$2 WHERE id=$3",
		c.Name, c.Description, c.ID,
	)
	return err
}

func (r *CategoryRepository) Delete(id int) error {
	_, err := r.DB.Exec("DELETE FROM categories WHERE id=$1", id)
	return err
}
