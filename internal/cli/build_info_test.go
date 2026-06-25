package cli

import (
	"testing"

	"github.com/issy20/chat-grove/internal/update"

	"github.com/stretchr/testify/assert"
)

func TestBuildInfo_ZeroValue(t *testing.T) {
	var b BuildInfo
	assert.Equal(t, "", b.Version)
	assert.Equal(t, "", b.Commit)
	assert.Equal(t, "", b.BuildDate)
}

func TestWithBuildInfo_SetsField(t *testing.T) {
	var c config
	b := BuildInfo{Version: "1.2.3", Commit: "abc1234", BuildDate: "2026-05-13"}
	WithBuildInfo(b)(&c)
	assert.Equal(t, b, c.buildInfo)
}

func TestWithUpdateChecker_SetsField(t *testing.T) {
	var c config
	ch := update.NewChecker()
	WithUpdateChecker(ch)(&c)
	assert.Same(t, ch, c.updateChecker)
}

func TestWithBuildInfo_LastWins(t *testing.T) {
	var c config
	WithBuildInfo(BuildInfo{Version: "1.0.0"})(&c)
	WithBuildInfo(BuildInfo{Version: "2.0.0"})(&c)
	assert.Equal(t, "2.0.0", c.buildInfo.Version)
}
