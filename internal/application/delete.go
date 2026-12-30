package application

import (
	"devegoper-svc-golden/internal/domain/contracts"
	"devegoper-svc-golden/internal/domain/types"
)

type DeleteService struct {
	repository contracts.Persistence
}

func NewDeleteService(repository contracts.Persistence) DeleteService {
	return DeleteService{
		repository: repository,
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
