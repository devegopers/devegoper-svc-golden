package contracts

import (
	"devegoper-svc-golden/internal/domain/models"
	"devegoper-svc-golden/internal/domain/types"
)

type Persistence interface {
	Create(model models.Faq) error
	Update(model models.Faq) error
	Delete(id types.Id) error
	Get(id types.Id) (models.Faq, error)
	List() ([]models.Faq, error)
}
