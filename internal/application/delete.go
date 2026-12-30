package application

import (
	"devegoper-svc-golden/internal/domain/contracts"
	"devegoper-svc-golden/internal/domain/types"
)

type DeleteService struct {
	repository contracts.Persistence
	logger     contracts.Logger
}

func NewDeleteService(repository contracts.Persistence, logger contracts.Logger) DeleteService {
	return DeleteService{
		repository: repository,
		logger:     logger,
	}
}

func (s DeleteService) Do(id string) error {
	validId, err := types.NewIdFromString(id)
	if err != nil {
		return err
	}

	err = s.repository.Delete(validId)
	if err != nil {
		return err
	}

	return nil
}
