package tag

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeHelpers(t *testing.T) {
	assert.Equal(t, "go", NormalizeName("  Go  "))
	assert.Equal(t, "query", NormalizeQuery(" Query "))
	assert.Equal(t, "#fff", NormalizeColor("  #fff  "))
	assert.Equal(t, "desc", NormalizeDescription(" desc "))
}

func TestValidateName(t *testing.T) {
	assert.ErrorIs(t, ValidateName(""), ErrNameEmpty)
	assert.ErrorIs(t, ValidateName(strings.Repeat("a", NameMaxLength+1)), ErrNameTooLong)
	assert.NoError(t, ValidateName("golang"))
}

func TestTagNormalizeAndValidateMethods(t *testing.T) {
	var nilTag *Tag
	assert.NotPanics(t, func() { nilTag.ApplyNormalizedName() })
	assert.NotPanics(t, func() { nilTag.ApplyNormalizedMeta() })
	assert.NoError(t, nilTag.ValidateName())

	tag := &Tag{
		Name:        "  GoLang ",
		Color:       " #fff ",
		Description: " about go ",
	}
	tag.ApplyNormalizedName()
	tag.ApplyNormalizedMeta()

	assert.Equal(t, "golang", tag.Name)
	assert.Equal(t, "#fff", tag.Color)
	assert.Equal(t, "about go", tag.Description)
	assert.NoError(t, tag.ValidateName())
}
