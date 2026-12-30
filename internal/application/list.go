package application

import (
	"devegoper-svc-golden/internal/domain/contracts"
	"devegoper-svc-golden/internal/domain/models"
)

type ListService struct {
	repository contracts.Persistence
}

func NewListService(repository contracts.Persistence) ListService {
	return ListService{
		repository: repository,
	}
}

func (s ListService) Do() ([]models.Faq, error) {
	return s.repository.List()
}
