package persistence

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var fixedTime = time.Date(2026, 5, 5, 12, 0, 0, 0, time.UTC)

func fixedClock() time.Time { return fixedTime }

func TestGenerateID_FixedClockAndRand(t *testing.T) {
	rand := bytes.NewReader([]byte{0xa3, 0xf9, 0xb2, 0xc1})

	got, err := generateID(fixedClock, rand)
	require.NoError(t, err)
	assert.Equal(t, "2026-05-05_a3f9b2c1", got)
}

func TestGenerateID_ShortRandFails(t *testing.T) {
	rand := bytes.NewReader([]byte{0x01, 0x02}) // only 2 bytes

	_, err := generateID(fixedClock, rand)
	require.Error(t, err)
	assert.True(t, errors.Is(err, io.ErrUnexpectedEOF) || err.Error() != "",
		"should error when rand source is short")
}

func TestGenerateID_DifferentSeedsDifferentIDs(t *testing.T) {
	rand1 := bytes.NewReader([]byte{0x00, 0x00, 0x00, 0x01})
	rand2 := bytes.NewReader([]byte{0xff, 0xff, 0xff, 0xfe})

	id1, err := generateID(fixedClock, rand1)
	require.NoError(t, err)
	id2, err := generateID(fixedClock, rand2)
	require.NoError(t, err)

	assert.NotEqual(t, id1, id2)
}

func TestValidateID_Valid(t *testing.T) {
	cases := []string{
		"2026-05-05_a3f9b2c1",
		"abc123",
		"a-b-c",
		"a_b_c",
		"ABC_def-123",
	}
	for _, id := range cases {
		t.Run(id, func(t *testing.T) {
			assert.NoError(t, validateID(id))
		})
	}
}

func TestValidateID_Invalid(t *testing.T) {
	cases := []struct {
		name string
		id   string
	}{
		{"empty", ""},
		{"single dot", "."},
		{"double dot", ".."},
		{"path traversal", "../../../etc/passwd"},
		{"forward slash", "foo/bar"},
		{"backslash", "foo\\bar"},
		{"trailing slash", "foo/"},
		{"leading slash", "/foo"},
		{"null byte", "foo\x00bar"},
		{"space", "name with space"},
		{"japanese", "テスト"},
		{"emoji", "test🎉"},
		{"colon", "foo:bar"},
		{"asterisk", "foo*bar"},
		{"question mark", "foo?bar"},
		{"pipe", "foo|bar"},
		{"newline", "foo\nbar"},
		{"tab", "foo\tbar"},
		{"hash", "foo#bar"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateID(tc.id)
			require.Error(t, err, "id=%q should be invalid", tc.id)
			assert.True(t, errors.Is(err, ErrInvalidID),
				"error should wrap ErrInvalidID, got: %v", err)
		})
	}
}
