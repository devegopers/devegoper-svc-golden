package application_test

import (
	"testing"
	"devegoper-svc-golden/internal/application"
	"devegoper-svc-golden/internal/domain/models"
	"devegoper-svc-golden/internal/tests"

	"github.com/stretchr/testify/assert"
)

var listRepository = tests.NewMockSpyRepository()
var listLogger = tests.NewStubLogger()

func TestList_ItShouldCreateAResources(t *testing.T) {
	sut := application.NewListService(&listRepository, listLogger)
	model, err := sut.Do()

	assert.Nil(t, err)
	assert.IsType(t, []models.Faq{}, model)
	assert.True(t, listRepository.ListHaveBeenCalled())
}
