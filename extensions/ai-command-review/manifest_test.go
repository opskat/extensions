package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opskat/opskat/pkg/extmanifest"
)

// manifest.json 必须能被宿主严格解析：hostABI 1.2 才允许声明 ai 权限，
// commandReviewer 要和 describe 里声明的审核器一致。
func TestManifestDeclaresReviewerAndAIPermission(t *testing.T) {
	raw, err := os.ReadFile("manifest.json")
	require.NoError(t, err)
	m, err := extmanifest.Parse(raw)
	require.NoError(t, err)

	assert.Equal(t, "ai-command-review", m.Name)
	assert.Equal(t, "0.1.0", m.Version)
	assert.Equal(t, "1.17.0", m.MinAppVersion)
	assert.Equal(t, "1.2", m.HostABI)
	assert.True(t, m.Permissions.AI)
	assert.True(t, m.Contributes.CommandReviewer)
}
