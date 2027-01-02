package application_test

import (
	"devegoper-svc-golden/internal/application"
	"devegoper-svc-golden/internal/domain/types"
	"devegoper-svc-golden/internal/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

var updateRepository = tests.NewMockSpyRepository()

func TestUpdate_ItShouldUpdateAResourceOnValidValues(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository)
	err := sut.Do(tests.ValidId, tests.ValidName, tests.ValidDescription, tests.ValidTags)

	assert.Nil(t, err)
	assert.True(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository)
	err := sut.Do(tests.NotValidId, tests.ValidName, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidName(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository)
	err := sut.Do(tests.ValidId, tests.NotValidName, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidName.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidDescription(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository)
	err := sut.Do(tests.ValidId, tests.ValidName, tests.NotValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository)
	err := sut.Do(tests.ValidId, tests.ValidName, tests.ValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidValues(t *testing.T) {
	sut := application.NewUpdateService(&updateRepository)
	err := sut.Do(tests.ValidId, tests.ValidName, tests.NotValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}
