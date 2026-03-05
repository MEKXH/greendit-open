package upload

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeAndValidateFileName(t *testing.T) {
	assert.Equal(t, "file.png", NormalizeFileName("  file.png  "))
	assert.ErrorIs(t, ValidateFileName(" "), ErrFileNameEmpty)
	assert.NoError(t, ValidateFileName("a.png"))
}

func TestNormalizeAndValidateCategory(t *testing.T) {
	assert.Equal(t, "image", NormalizeCategory(" IMAGE "))
	assert.ErrorIs(t, ValidateCategory(" "), ErrCategoryEmpty)
	assert.ErrorIs(t, ValidateCategory("unknown"), ErrCategoryInvalid)
	assert.NoError(t, ValidateCategory("image"))
}

func TestIsCategoryMatch(t *testing.T) {
	assert.True(t, IsCategoryMatch(" IMAGE ", "image"))
	assert.False(t, IsCategoryMatch("image", "video"))
}
