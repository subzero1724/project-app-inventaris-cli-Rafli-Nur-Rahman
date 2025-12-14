package service

import (
	"Inventaris/internal/models"
	repository "Inventaris/internal/repo"
	"errors"
)

type CategoryService struct {
	repo *repository.CategoryRepository
}

func NewCategoryService(r *repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: r}
}

func (s *CategoryService) Create(c models.Category) error {
	if c.Name == "" {
		return errors.New("nama kategori tidak boleh kosong")
	}
	return s.repo.Create(c)
}

func (s *CategoryService) GetAll() ([]models.Category, error) {
	return s.repo.FindAll()
}

func (s *CategoryService) GetByID(id int) (models.Category, error) {
	return s.repo.FindByID(id)
}

func (s *CategoryService) Update(c models.Category) error {
	return s.repo.Update(c)
}

func (s *CategoryService) Delete(id int) error {
	return s.repo.Delete(id)
}
