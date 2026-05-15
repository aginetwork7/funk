package resultchecker

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func errCheck1(ctx context.Context, err error) error {
	_ = ctx
	return err
}

func TestErrCheck(t *testing.T) {
	assert.Equal(t, len(GetErrCheckStacks()), 0)

	assert.Equal(t, RegisterErrCheck(errCheck1), true)
	assert.Equal(t, len(GetErrCheckStacks()), 1)

	assert.Equal(t, RegisterErrCheck(errCheck1), false)
	assert.Equal(t, len(GetErrCheckStacks()), 1)
	short := GetErrCheckStacks()[0].Short()
	assert.Contains(t, short, "resultchecker/checker_test.go:")
	assert.Contains(t, short, "errCheck1")

	RemoveErrCheck(errCheck1)
	assert.Equal(t, len(GetErrCheckStacks()), 0)
}
