package application_test

import (
	"devegoper-svc-golden/internal/application"
	"devegoper-svc-golden/internal/domain/models"
	"devegoper-svc-golden/internal/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

var listRepository = tests.NewMockSpyRepository()

func TestList_ItShouldCreateAResources(t *testing.T) {
	sut := application.NewListService(&listRepository)
	model, err := sut.Do()

	assert.Nil(t, err)
	assert.IsType(t, []models.Faq{}, model)
	assert.True(t, listRepository.ListHaveBeenCalled())
}
