package watchnamespace

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		value      string
		match      []string
		noMatch    []string
		namespaces []string
		all        bool
	}{
		{
			name:  "empty value watches every namespace",
			value: "",
			match: []string{"keycloak", "app-a"},
			all:   true,
		},
		{
			name:       "single namespace as upstream",
			value:      "keycloak",
			match:      []string{"keycloak"},
			noMatch:    []string{"keycloak-2", "app-a"},
			namespaces: []string{"keycloak"},
		},
		{
			name:       "list of names",
			value:      " infra-shared , keycloak,",
			match:      []string{"infra-shared", "keycloak"},
			noMatch:    []string{"app-a"},
			namespaces: []string{"infra-shared", "keycloak"},
		},
		{
			name:    "patterns include tenant namespaces",
			value:   "infra-*,app-*",
			match:   []string{"infra-shared", "infra-tenant-a", "app-tenant-a"},
			noMatch: []string{"keycloak", "application"},
		},
		{
			name:    "exclusions alone watch everything else",
			value:   "!infra-*,!app-*",
			match:   []string{"keycloak", "application"},
			noMatch: []string{"infra-shared", "app-tenant-a"},
		},
		{
			name:    "exclusion wins over inclusion",
			value:   "infra-*,!infra-keycloak-*",
			match:   []string{"infra-tenant-a"},
			noMatch: []string{"infra-keycloak-tenant-recovery"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f, err := Parse(tt.value)
			require.NoError(t, err)

			assert.True(t, f.Match(""), "cluster-scoped objects always match")

			for _, ns := range tt.match {
				assert.True(t, f.Match(ns), ns)
			}

			for _, ns := range tt.noMatch {
				assert.False(t, f.Match(ns), ns)
			}

			assert.Equal(t, tt.namespaces, f.Namespaces())
			assert.Equal(t, tt.all, f.All())
		})
	}
}

func TestParseRejectsInvalidEntries(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"app-[", "keycloak,!", "! "} {
		_, err := Parse(value)
		assert.Error(t, err, value)
	}
}
