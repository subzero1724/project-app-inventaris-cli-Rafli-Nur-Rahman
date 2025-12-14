package repository

import (
	"Inventaris/internal/models"
	"database/sql"
)

type ItemRepository struct {
	DB *sql.DB
}

func NewItemRepository(db *sql.DB) *ItemRepository {
	return &ItemRepository{DB: db}
}

func (r *ItemRepository) Create(i models.Item) error {
	_, err := r.DB.Exec(
		`INSERT INTO items(name,price,purchase_date,category_id)
		 VALUES($1,$2,$3,$4)`,
		i.Name, i.Price, i.PurchaseDate, i.CategoryID,
	)
	return err
}

func (r *ItemRepository) FindAll() ([]models.Item, error) {
	rows, err := r.DB.Query(
		`SELECT id,name,price,purchase_date,category_id FROM items`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Item
	for rows.Next() {
		var i models.Item
		rows.Scan(&i.ID, &i.Name, &i.Price, &i.PurchaseDate, &i.CategoryID)
		items = append(items, i)
	}
	return items, nil
}

func (r *ItemRepository) FindByID(id int) (models.Item, error) {
	var i models.Item
	err := r.DB.QueryRow(
		`SELECT id,name,price,purchase_date,category_id FROM items WHERE id=$1`,
		id,
	).Scan(&i.ID, &i.Name, &i.Price, &i.PurchaseDate, &i.CategoryID)
	return i, err
}

func (r *ItemRepository) Update(i models.Item) error {
	_, err := r.DB.Exec(
		`UPDATE items SET name=$1, price=$2, category_id=$3 WHERE id=$4`,
		i.Name, i.Price, i.CategoryID, i.ID,
	)
	return err
}

func (r *ItemRepository) Delete(id int) error {
	_, err := r.DB.Exec("DELETE FROM items WHERE id=$1", id)
	return err
}

func (r *ItemRepository) Search(keyword string) ([]models.Item, error) {
	rows, err := r.DB.Query(
		`SELECT id,name,price,purchase_date,category_id
		 FROM items WHERE name ILIKE '%' || $1 || '%'`,
		keyword,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Item
	for rows.Next() {
		var i models.Item
		rows.Scan(&i.ID, &i.Name, &i.Price, &i.PurchaseDate, &i.CategoryID)
		result = append(result, i)
	}
	return result, nil
}

func (r *ItemRepository) NeedReplacement() ([]models.Item, error) {
	rows, err := r.DB.Query(
		`SELECT id,name,price,purchase_date,category_id
		 FROM items WHERE CURRENT_DATE - purchase_date > 100`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Item
	for rows.Next() {
		var i models.Item
		rows.Scan(&i.ID, &i.Name, &i.Price, &i.PurchaseDate, &i.CategoryID)
		items = append(items, i)
	}
	return items, nil
}
