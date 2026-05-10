package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaskAPIKey(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"five chars all masked", "short", "*****"},
		{"nine chars all masked", "123456789", "*********"},
		{"exactly ten partial mask", "1234567890", "123456...7890"},
		{"long anthropic key (first 6 = 'sk-ant', last 4 = 'wxyz')",
			"sk-ant-api01-abcdefghijklmnopqrstuvwxyz",
			"sk-ant...wxyz"},
		{"50 char key (first 6 = 'abcdef', last 4 = 'UVWX')",
			"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWX",
			"abcdef...UVWX"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := maskAPIKey(tc.in)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestMaskAPIKey_LongKeyPreservesFirst6AndLast4(t *testing.T) {
	in := "abcdef0000000000000000000000zzzz"
	got := maskAPIKey(in)
	assert.Equal(t, "abcdef...zzzz", got)
	assert.Len(t, got, 13, "format: 6 + '...' (3) + 4 = 13 chars")
}
