package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDefaultConfig_ClockReturnsCurrentTimeUTC(t *testing.T) {
	cfg := defaultConfig()

	before := time.Now().UTC()
	got := cfg.clock()
	after := time.Now().UTC()

	assert.Equal(t, time.UTC, got.Location(), "default clock must return UTC")
	assert.False(t, got.Before(before.Add(-time.Second)), "got time too far in the past")
	assert.False(t, got.After(after.Add(time.Second)), "got time too far in the future")
}

func TestDefaultConfig_IDGeneratorIsMonotonic(t *testing.T) {
	cfg := defaultConfig()

	first := cfg.idGen()
	second := cfg.idGen()
	third := cfg.idGen()

	assert.Equal(t, NodeID(1), first)
	assert.Equal(t, NodeID(2), second)
	assert.Equal(t, NodeID(3), third)
}

func TestDefaultConfig_EachCallReturnsIndependentGenerator(t *testing.T) {
	cfg1 := defaultConfig()
	cfg2 := defaultConfig()

	assert.Equal(t, NodeID(1), cfg1.idGen())
	assert.Equal(t, NodeID(1), cfg2.idGen(), "each defaultConfig should have its own counter")
}

func TestWithClock_OverridesDefaultClock(t *testing.T) {
	fixed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfg := defaultConfig()

	WithClock(func() time.Time { return fixed })(&cfg)

	assert.Equal(t, fixed, cfg.clock())
}

func TestWithIDGenerator_OverridesDefaultIDGenerator(t *testing.T) {
	cfg := defaultConfig()

	WithIDGenerator(func() NodeID { return NodeID(42) })(&cfg)

	assert.Equal(t, NodeID(42), cfg.idGen())
	assert.Equal(t, NodeID(42), cfg.idGen(), "custom generator should be used on every call")
}

func TestOptions_ComposeMultiple(t *testing.T) {
	fixed := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	var counter NodeID

	cfg := defaultConfig()
	options := []Option{
		WithClock(func() time.Time { return fixed }),
		WithIDGenerator(func() NodeID {
			counter++
			return counter * 10
		}),
	}
	for _, opt := range options {
		opt(&cfg)
	}

	assert.Equal(t, fixed, cfg.clock())
	assert.Equal(t, NodeID(10), cfg.idGen())
	assert.Equal(t, NodeID(20), cfg.idGen())
}
