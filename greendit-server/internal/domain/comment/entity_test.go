package comment

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateContent(t *testing.T) {
	assert.ErrorIs(t, ValidateContent(""), ErrContentEmpty)
	assert.ErrorIs(t, ValidateContent(strings.Repeat("a", ContentMaxLength+1)), ErrContentTooLong)
	assert.NoError(t, ValidateContent("ok"))
}

func TestCommentMethods(t *testing.T) {
	parentID := uint(1)
	c := &Comment{ParentID: &parentID}
	assert.True(t, c.IsReply())

	c.ParentID = nil
	assert.False(t, c.IsReply())

	c.Depth = 5
	c.ResetDepth()
	assert.Equal(t, 0, c.Depth)

	assert.NoError(t, c.ApplyParentDepth(0))
	assert.Equal(t, 1, c.Depth)

	assert.ErrorIs(t, c.ApplyParentDepth(MaxDepth), ErrMaxDepthExceeded)
}

func TestCommentMethods_NilReceiver(t *testing.T) {
	var c *Comment
	assert.False(t, c.IsReply())
	assert.NotPanics(t, func() { c.ResetDepth() })
	assert.NoError(t, c.ApplyParentDepth(1))
}
