package tui

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/bubbles/key"
	"github.com/stretchr/testify/assert"
)

func TestDefaultKeymap_HasExpectedKeys(t *testing.T) {
	km := defaultKeymap()
	cases := []struct {
		name string
		bind key.Binding
		key  string
	}{
		{"TreeJ", km.TreeJ, "j"},
		{"TreeK", km.TreeK, "k"},
		{"Quit", km.Quit, "ctrl+c"},
		{"Help", km.Help, "?"},
		{"Tab", km.Tab, "tab"},
		{"TreeEnter", km.TreeEnter, "enter"},
		{"TreeD", km.TreeD, "d"},
		{"TreeB", km.TreeB, "b"},
		{"TreeU", km.TreeU, "u"},
		{"TreeE", km.TreeE, "e"},
		{"TreeM", km.TreeM, "m"},
		{"TreeR", km.TreeR, "r"},
		{"TreeX", km.TreeX, "x"},
		{"TreeXRecursive", km.TreeXRecursive, "X"},
		{"InputSubmit", km.InputSubmit, "enter"},
		{"InputCancel", km.InputCancel, "esc"},
		{"MemoSave", km.MemoSave, "ctrl+s"},
		{"MemoCancel", km.MemoCancel, "esc"},
		{"ConfirmYes", km.ConfirmYes, "y"},
		{"ConfirmNo", km.ConfirmNo, "n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Contains(t, tc.bind.Keys(), tc.key)
		})
	}
}

func TestDefaultKeymap_AllBindingsNonEmpty(t *testing.T) {
	km := defaultKeymap()
	v := reflect.ValueOf(km)
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		name := v.Type().Field(i).Name
		b, ok := field.Interface().(key.Binding)
		if !ok {
			continue
		}
		assert.NotEmpty(t, b.Keys(), "binding %s has no keys", name)
	}
}
