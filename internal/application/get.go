package application

import (
	"devegoper-svc-golden/internal/domain/contracts"
	"devegoper-svc-golden/internal/domain/models"
	"devegoper-svc-golden/internal/domain/types"
)

type GetService struct {
	repository contracts.Persistence
}

func NewGetService(repository contracts.Persistence) GetService {
	return GetService{
		repository: repository,
	}
}

func (s GetService) Do(id string) (models.Faq, error) {
	validId, err := types.NewIdFromString(id)
	if err != nil {
		return models.Faq{}, err
	}

	return s.repository.Get(validId)
}
