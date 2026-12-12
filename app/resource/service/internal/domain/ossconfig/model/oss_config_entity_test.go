package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCloneReturnsIndependentEntity(t *testing.T) {
	original := &OssConfigE{ID: 1, ConfigKey: "web"}

	clone := original.Clone()

	require.NotSame(t, original, clone)
	require.Equal(t, original.ID, clone.ID)
	require.Equal(t, original.ConfigKey, clone.ConfigKey)
}

func TestNormalizeDefaultsDoesNotChooseStorageProvider(t *testing.T) {
	entity := &OssConfigE{ID: 1}
	entity.NormalizeDefaults()
	require.Empty(t, entity.Service)
}
