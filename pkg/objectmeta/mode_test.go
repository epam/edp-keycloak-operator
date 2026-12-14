package objectmeta

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestGetMode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		annotations map[string]string
		want        Mode
		wantErr     bool
	}{
		{name: "no annotation enforces", annotations: nil, want: ModeEnforce},
		{name: "create-only", annotations: map[string]string{ManagementModeAnnotation: "create-only"}, want: ModeCreateOnly},
		{name: "paused", annotations: map[string]string{ManagementModeAnnotation: "paused"}, want: ModePaused},
		{name: "empty value is rejected", annotations: map[string]string{ManagementModeAnnotation: ""}, wantErr: true},
		{name: "typo is rejected", annotations: map[string]string{ManagementModeAnnotation: "pause"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := GetMode(&v1.ObjectMeta{Annotations: tt.annotations})
			if tt.wantErr {
				require.Error(t, err)
				assert.False(t, IsCreateOnly(&v1.ObjectMeta{Annotations: tt.annotations}))

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.want == ModeCreateOnly, IsCreateOnly(&v1.ObjectMeta{Annotations: tt.annotations}))
		})
	}
}

func TestModeChanged(t *testing.T) {
	t.Parallel()

	paused := &v1.ObjectMeta{Annotations: map[string]string{ManagementModeAnnotation: "paused"}}
	createOnly := &v1.ObjectMeta{Annotations: map[string]string{ManagementModeAnnotation: "create-only"}}
	none := &v1.ObjectMeta{}

	assert.True(t, ModeChanged(paused, createOnly))
	assert.True(t, ModeChanged(paused, none))
	assert.False(t, ModeChanged(paused, paused.DeepCopy()))
	assert.False(t, ModeChanged(none, &v1.ObjectMeta{Annotations: map[string]string{"other": "x"}}))
}
