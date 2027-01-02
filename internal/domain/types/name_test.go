package types_test

import (
	"devegoper-svc-golden/internal/domain/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestName_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	value := "valid-value"

	sut, err := types.NewName(value)

	assert.Nil(t, err)
	assert.IsType(t, types.Name{}, sut)
}

func TestName_ItShouldResultAnErrorOnInvalidValue(t *testing.T) {
	value := "123invalid-bad"

	sut, err := types.NewName(value)

	assert.Empty(t, sut)
	assert.ErrorIs(t, types.ErrInvalidName, err)
}
