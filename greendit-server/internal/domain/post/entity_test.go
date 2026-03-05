package post

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsValidBlockType(t *testing.T) {
	assert.True(t, IsValidBlockType(BlockTypeText))
	assert.True(t, IsValidBlockType(BlockTypeImage))
	assert.True(t, IsValidBlockType(BlockTypeVideo))
	assert.True(t, IsValidBlockType(BlockTypeLink))
	assert.True(t, IsValidBlockType(BlockTypePoll))
	assert.False(t, IsValidBlockType(ContentBlockType("unknown")))
}

func TestValidateTitle(t *testing.T) {
	assert.ErrorIs(t, ValidateTitle(" "), ErrTitleEmpty)
	assert.ErrorIs(t, ValidateTitle(strings.Repeat("a", TitleMaxLength+1)), ErrTitleTooLong)
	assert.NoError(t, ValidateTitle("  hello  "))
}

func TestValidateContentBlocks(t *testing.T) {
	assert.ErrorIs(t, ValidateContentBlocks(nil), ErrNoContentBlocks)

	tooMany := make([]ContentBlockInput, MaxContentBlocks+1)
	for i := range tooMany {
		tooMany[i] = ContentBlockInput{Type: BlockTypeText, Content: "x"}
	}
	assert.ErrorIs(t, ValidateContentBlocks(tooMany), ErrTooManyBlocks)

	assert.ErrorIs(t, ValidateContentBlocks([]ContentBlockInput{{Type: ContentBlockType("bad"), Content: "x"}}), ErrInvalidBlockType)
	assert.ErrorIs(t, ValidateContentBlocks([]ContentBlockInput{{Type: BlockTypeText, Content: strings.Repeat("x", ContentMaxLength+1)}}), ErrContentTooLong)
	assert.ErrorIs(t, ValidateContentBlocks([]ContentBlockInput{{Type: BlockTypeLink, Content: strings.Repeat("x", ContentMaxLength+1)}}), ErrContentTooLong)
	assert.ErrorIs(t, ValidateContentBlocks([]ContentBlockInput{{Type: BlockTypeImage, Title: strings.Repeat("x", BlockTitleMaxLength+1)}}), ErrBlockTitleTooLong)

	assert.NoError(t, ValidateContentBlocks([]ContentBlockInput{
		{Type: BlockTypeImage, URL: "https://img"},
		{Type: BlockTypeText, Content: "text"},
	}))
}

func TestValidateUpdateFields(t *testing.T) {
	cleaned, err := ValidateUpdateFields(map[string]interface{}{
		"title":   "new",
		"summary": "sum",
		"bad":     "ignored",
	}, false)
	assert.NoError(t, err)
	assert.Equal(t, "new", cleaned["title"])
	assert.Equal(t, "sum", cleaned["summary"])
	_, exists := cleaned["bad"]
	assert.False(t, exists)

	_, err = ValidateUpdateFields(map[string]interface{}{"bad": "x"}, false)
	assert.ErrorIs(t, err, ErrNoValidUpdateField)

	cleaned, err = ValidateUpdateFields(map[string]interface{}{"bad": "x"}, true)
	assert.NoError(t, err)
	assert.Empty(t, cleaned)
}

func TestPostContentHelpers(t *testing.T) {
	p := &Post{
		ContentBlocks: []ContentBlock{
			{Type: BlockTypeText, Content: "text-1"},
			{Type: BlockTypeImage, URL: "https://img"},
			{Type: BlockTypeText, Content: "text-2"},
		},
	}

	assert.True(t, p.HasContentType(BlockTypeImage))
	assert.False(t, p.HasContentType(BlockTypePoll))

	textBlocks := p.GetContentBlocks(BlockTypeText)
	require.Len(t, textBlocks, 2)
	assert.Equal(t, "text-1", textBlocks[0].Content)
	assert.Equal(t, "text-2", textBlocks[1].Content)

	firstText := p.GetFirstContentBlock(BlockTypeText)
	require.NotNil(t, firstText)
	assert.Equal(t, "text-1", firstText.Content)
	assert.Nil(t, p.GetFirstContentBlock(BlockTypePoll))
}

func TestGenerateSummary(t *testing.T) {
	pText := &Post{ContentBlocks: []ContentBlock{{Type: BlockTypeText, Content: "hello"}}}
	assert.Equal(t, "hello", pText.GenerateSummary())

	pLink := &Post{ContentBlocks: []ContentBlock{{Type: BlockTypeLink, Content: "link-desc"}}}
	assert.Equal(t, "link-desc", pLink.GenerateSummary())

	longText := strings.Repeat("a", 250)
	pLong := &Post{ContentBlocks: []ContentBlock{{Type: BlockTypeText, Content: longText}}}
	summary := pLong.GenerateSummary()
	assert.Len(t, summary, 203)
	assert.True(t, strings.HasSuffix(summary, "..."))
}
