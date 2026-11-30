package v1alpha1

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/utils/ptr"

	"github.com/epam/edp-keycloak-operator/api/common"
)

func TestAllowsNamespace_EmptyOperatorNamespace(t *testing.T) {
	t.Parallel()

	assert.False(t, (&ClusterKeycloak{}).AllowsNamespace("", ""))
	assert.False(t, (&ClusterKeycloakRealm{}).AllowsNamespace("", ""))
}

func TestAllowsNamespace(t *testing.T) {
	t.Parallel()

	const operatorNamespace = "operator-ns"

	tests := []struct {
		name      string
		list      *[]common.NamespaceName
		namespace string
		want      bool
	}{
		{
			name:      "unset allows the operator namespace",
			list:      nil,
			namespace: operatorNamespace,
			want:      true,
		},
		{
			name:      "unset denies another namespace",
			list:      nil,
			namespace: "team",
			want:      false,
		},
		{
			name:      "unset denies the empty namespace",
			list:      nil,
			namespace: "",
			want:      false,
		},
		{
			name:      "list allows a listed namespace",
			list:      ptr.To([]common.NamespaceName{"team"}),
			namespace: "team",
			want:      true,
		},
		{
			name:      "list replaces the default: operator namespace denied when not listed",
			list:      ptr.To([]common.NamespaceName{"team"}),
			namespace: operatorNamespace,
			want:      false,
		},
		{
			name:      "list allows the operator namespace when listed",
			list:      ptr.To([]common.NamespaceName{"team", operatorNamespace}),
			namespace: operatorNamespace,
			want:      true,
		},
		{
			name:      "list compares exact names",
			list:      ptr.To([]common.NamespaceName{"team"}),
			namespace: "team-a",
			want:      false,
		},
		{
			name:      "empty list denies the operator namespace",
			list:      ptr.To([]common.NamespaceName{}),
			namespace: operatorNamespace,
			want:      false,
		},
		{
			name:      "empty list denies any namespace",
			list:      ptr.To([]common.NamespaceName{}),
			namespace: "team",
			want:      false,
		},
		{
			name:      "list does not allow the empty namespace",
			list:      ptr.To([]common.NamespaceName{"team"}),
			namespace: "",
			want:      false,
		},
		{
			name:      "wildcard allows another namespace",
			list:      ptr.To([]common.NamespaceName{common.AllNamespaces}),
			namespace: "team",
			want:      true,
		},
		{
			name:      "wildcard allows the operator namespace",
			list:      ptr.To([]common.NamespaceName{common.AllNamespaces}),
			namespace: operatorNamespace,
			want:      true,
		},
		{
			name:      "wildcard does not allow the empty namespace",
			list:      ptr.To([]common.NamespaceName{common.AllNamespaces}),
			namespace: "",
			want:      false,
		},
		{
			name:      "wildcard next to another entry is not a wildcard",
			list:      ptr.To([]common.NamespaceName{common.AllNamespaces, "other"}),
			namespace: "team",
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run("ClusterKeycloak/"+tt.name, func(t *testing.T) {
			t.Parallel()

			obj := &ClusterKeycloak{Spec: ClusterKeycloakSpec{AllowedNamespaces: tt.list}}

			assert.Equal(t, tt.want, obj.AllowsNamespace(tt.namespace, operatorNamespace))
		})

		t.Run("ClusterKeycloakRealm/"+tt.name, func(t *testing.T) {
			t.Parallel()

			obj := &ClusterKeycloakRealm{Spec: ClusterKeycloakRealmSpec{AllowedNamespaces: tt.list}}

			assert.Equal(t, tt.want, obj.AllowsNamespace(tt.namespace, operatorNamespace))
		})
	}
}
