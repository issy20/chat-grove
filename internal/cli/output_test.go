package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrintOK(t *testing.T) {
	var b bytes.Buffer
	printOK(&b, "saved %s", "key")
	assert.Equal(t, "✓ saved key\n", b.String())
}

func TestPrintErr(t *testing.T) {
	var b bytes.Buffer
	printErr(&b, "%s", "boom")
	assert.Equal(t, "✗ boom\n", b.String())
}

func TestPrintWarn(t *testing.T) {
	var b bytes.Buffer
	printWarn(&b, "fallback")
	assert.Equal(t, "⚠ fallback\n", b.String())
}

func TestPrintRaw_NoSymbolNoNewline(t *testing.T) {
	var b bytes.Buffer
	printRaw(&b, "hi")
	assert.Equal(t, "hi", b.String())
}

func TestPrintHelpers_NoArgs(t *testing.T) {
	var b bytes.Buffer
	printOK(&b, "done")
	assert.Equal(t, "✓ done\n", b.String())
}

func TestPrintHelpers_MultipleArgs(t *testing.T) {
	var b bytes.Buffer
	printErr(&b, "%d %s", 42, "items")
	assert.Equal(t, "✗ 42 items\n", b.String())
}
