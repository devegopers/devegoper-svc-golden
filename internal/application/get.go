package application

import (
	"devegoper-svc-golden/internal/domain/contracts"
	"devegoper-svc-golden/internal/domain/models"
	"devegoper-svc-golden/internal/domain/types"
)

type GetService struct {
	repository contracts.Persistence
	logger     contracts.Logger
}

func NewGetService(repository contracts.Persistence, logger contracts.Logger) GetService {
	return GetService{
		repository: repository,
		logger:     logger,
	}
}

func (s GetService) Do(id string) (models.Faq, error) {
	validId, err := types.NewIdFromString(id)
	if err != nil {
		return models.Faq{}, err
	}

	return s.repository.Get(validId)
}
