package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeImage(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"no changes", "ghcr.io/ckotzbauer/foo:latest", "ghcr.io/ckotzbauer/foo:latest"},
		{"leading whitespace", "  registry.example.com/app:v1.2", "registry.example.com/app:v1.2"},
		{"trailing whitespace", "registry.example.com/app:v1.2\t", "registry.example.com/app:v1.2"},
		{"uppercase tag", "registry.example.com/app:V1.0", "registry.example.com/app:v1.0"},
		{"mixed-case tag", "registry.example.com/app:LatEst", "registry.example.com/app:latest"},
		{"registry port kept", "localhost:5000/team/app:PROD", "localhost:5000/team/app:prod"},
		{"no tag", "registry.example.com/app", "registry.example.com/app"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NormalizeImage(tt.in))
		})
	}
}