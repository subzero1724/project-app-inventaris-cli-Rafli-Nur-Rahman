package service

import (
	"Inventaris/internal/models"
	repository "Inventaris/internal/repo"
	"errors"
	"time"
)

type ItemService struct {
	repo *repository.ItemRepository
}

func NewItemService(r *repository.ItemRepository) *ItemService {
	return &ItemService{repo: r}
}

func (s *ItemService) Create(i models.Item) error {
	if i.Name == "" {
		return errors.New("nama barang tidak boleh kosong")
	}
	return s.repo.Create(i)
}

func (s *ItemService) GetAll() ([]models.Item, error) {
	return s.repo.FindAll()
}

func (s *ItemService) GetByID(id int) (models.Item, error) {
	return s.repo.FindByID(id)
}

func (s *ItemService) Update(i models.Item) error {
	return s.repo.Update(i)
}

func (s *ItemService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *ItemService) Search(keyword string) ([]models.Item, error) {
	return s.repo.Search(keyword)
}

func Depreciation(price float64, years int) float64 {
	value := price
	for i := 0; i < years; i++ {
		value -= value * 0.2
	}
	return value
}

func YearsUsed(date time.Time) int {
	return int(time.Since(date).Hours() / 24 / 365)
}
