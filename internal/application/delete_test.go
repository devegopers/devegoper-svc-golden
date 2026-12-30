package application_test

import (
	"testing"
	"devegoper-svc-golden/internal/application"
	"devegoper-svc-golden/internal/domain/types"
	"devegoper-svc-golden/internal/tests"

	"github.com/stretchr/testify/assert"
)

var deleteRepository = tests.NewMockSpyRepository()
var deleteLogger = tests.NewStubLogger()

func TestDelete_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	sut := application.NewDeleteService(&deleteRepository, deleteLogger)
	err := sut.Do(tests.ValidId)

	assert.Nil(t, err)
	assert.True(t, deleteRepository.DeleteHaveBeenCalled())
}

func TestDelete_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	sut := application.NewDeleteService(&deleteRepository, deleteLogger)
	err := sut.Do(tests.NotValidId)

	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, deleteRepository.DeleteHaveBeenCalled())
}
