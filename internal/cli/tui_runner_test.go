package cli

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTUIRunner_InterfaceShape(t *testing.T) {
	pt := reflect.TypeOf((*TUIRunner)(nil)).Elem()
	require.Equal(t, 1, pt.NumMethod(), "TUIRunner should have exactly 1 method")

	m, ok := pt.MethodByName("Run")
	require.True(t, ok)
	assert.Equal(t, 2, m.Type.NumIn(), "Run takes ctx + opts")
	require.Equal(t, 1, m.Type.NumOut())
	ctxT := reflect.TypeOf((*context.Context)(nil)).Elem()
	assert.True(t, m.Type.In(0).Implements(ctxT))
	assert.Equal(t, reflect.TypeOf(RunOpts{}), m.Type.In(1))
	errT := reflect.TypeOf((*error)(nil)).Elem()
	assert.Equal(t, errT, m.Type.Out(0))
}

func TestRunOpts_ZeroValueIsNotNew(t *testing.T) {
	var o RunOpts
	assert.False(t, o.IsNew)
	assert.Empty(t, o.SessionID)
}
