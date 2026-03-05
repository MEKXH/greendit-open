package community

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeAndValidateName(t *testing.T) {
	c := &Community{Name: "  GoLang  "}
	c.ApplyNormalizedName()
	assert.Equal(t, "golang", c.Name)
	assert.NoError(t, c.ValidateName())

	assert.ErrorIs(t, (&Community{Name: "ab"}).ValidateName(), ErrNameLengthInvalid)
	assert.ErrorIs(t, (&Community{Name: strings.Repeat("a", NameMaxLength+1)}).ValidateName(), ErrNameLengthInvalid)
	assert.ErrorIs(t, (&Community{Name: "go lang"}).ValidateName(), ErrNameCharInvalid)
	assert.ErrorIs(t, (&Community{Name: "_golang"}).ValidateName(), ErrNamePrefixInvalid)
	assert.ErrorIs(t, (&Community{Name: "admin"}).ValidateName(), ErrNameReserved)
}

func TestValidateTitleDescriptionRules(t *testing.T) {
	assert.ErrorIs(t, ValidateTitle(" "), ErrTitleEmpty)
	assert.ErrorIs(t, ValidateTitle(strings.Repeat("a", TitleMaxLength+1)), ErrTitleTooLong)
	assert.NoError(t, ValidateTitle("title"))

	assert.ErrorIs(t, ValidateDescription(strings.Repeat("d", DescriptionMaxLength+1)), ErrDescriptionTooLong)
	assert.NoError(t, ValidateDescription("desc"))

	assert.ErrorIs(t, ValidateRules(strings.Repeat("r", RulesMaxLength+1)), ErrRulesTooLong)
	assert.NoError(t, ValidateRules("rules"))
}

func TestValidateUpdateFields(t *testing.T) {
	cleaned, err := ValidateUpdateFields(map[string]interface{}{
		"title":       "t",
		"description": "d",
		"invalid":     "x",
	})
	assert.NoError(t, err)
	assert.Equal(t, "t", cleaned["title"])
	assert.Equal(t, "d", cleaned["description"])
	_, exists := cleaned["invalid"]
	assert.False(t, exists)

	_, err = ValidateUpdateFields(map[string]interface{}{"x": "y"})
	assert.ErrorIs(t, err, ErrNoValidUpdateField)
}

func TestCanSubscribe(t *testing.T) {
	var nilCommunity *Community
	assert.NoError(t, nilCommunity.CanSubscribe(1))

	privateCommunity := &Community{IsPrivate: true, OwnerID: 1}
	assert.NoError(t, privateCommunity.CanSubscribe(1))
	assert.ErrorIs(t, privateCommunity.CanSubscribe(2), ErrPrivateSubscribe)

	publicCommunity := &Community{IsPrivate: false, OwnerID: 1}
	assert.NoError(t, publicCommunity.CanSubscribe(2))
}

func TestCommunityNameMethods_NilReceiver(t *testing.T) {
	var nilCommunity *Community

	assert.NotPanics(t, func() {
		nilCommunity.ApplyNormalizedName()
	})

	assert.NoError(t, nilCommunity.ValidateName())
}
