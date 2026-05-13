package update

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCompareSemver_TableDriven(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want int
	}{
		{"a < b patch", "1.2.3", "1.2.4", -1},
		{"a < b minor", "1.2.3", "1.3.0", -1},
		{"a < b major", "1.2.3", "2.0.0", -1},
		{"equal", "1.2.3", "1.2.3", 0},
		{"a > b patch", "1.2.4", "1.2.3", 1},
		{"a > b major", "2.0.0", "1.99.99", 1},
		{"v prefix on left", "v1.2.3", "1.2.3", 0},
		{"v prefix on right", "1.2.3", "v1.2.3", 0},
		{"v prefix both", "v1.2.3", "v1.2.4", -1},
		{"shorter is padded", "1.2", "1.2.0", 0},
		{"shorter as smaller", "1.2", "1.2.1", -1},
		{"invalid left", "abc", "1.2.3", 0},
		{"invalid right", "1.2.3", "abc", 0},
		{"both invalid", "abc", "xyz", 0},
		{"empty strings", "", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CompareSemver(tc.a, tc.b)
			switch {
			case tc.want < 0:
				assert.Negative(t, got)
			case tc.want > 0:
				assert.Positive(t, got)
			default:
				assert.Zero(t, got)
			}
		})
	}
}

func TestIsDev_TableDriven(t *testing.T) {
	cases := []struct {
		v    string
		want bool
	}{
		{"", true},
		{"dev", true},
		{"DEV", true},
		{"abc", true},
		{"1.2.3", false},
		{"v1.0.0", false},
		{"1.2", false},
	}
	for _, tc := range cases {
		t.Run(tc.v, func(t *testing.T) {
			assert.Equal(t, tc.want, IsDev(tc.v))
		})
	}
}
