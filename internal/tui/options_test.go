package tui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	configpkg "github.com/issy20/chat-grove/internal/config"
	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
	providerpkg "github.com/issy20/chat-grove/internal/provider"
	"github.com/issy20/chat-grove/internal/provider/registry"

	"github.com/stretchr/testify/assert"
)

// fakeResolver は registry.Resolver の最小スタブ。
type fakeResolver struct{}

func (fakeResolver) Get(name string) (providerpkg.Provider, error) {
	return nil, &providerpkg.ProviderError{Provider: name, Code: providerpkg.ErrUnknownProvider}
}

// keyNotSetResolver は ErrKeyNotSet を返す Resolver スタブ。
type keyNotSetResolver struct{}

func (keyNotSetResolver) Get(name string) (providerpkg.Provider, error) {
	return nil, configpkg.ErrKeyNotSet
}

// stubOKResolver は何らかの Provider を返す Resolver スタブ。
type stubOKResolver struct{}

func (stubOKResolver) Get(name string) (providerpkg.Provider, error) {
	return &providerStub{}, nil
}

// インターフェース充足を compile time で保証
var (
	_ registry.Resolver = fakeResolver{}
	_ registry.Resolver = keyNotSetResolver{}
	_ registry.Resolver = stubOKResolver{}
)

func newTestConfigManager(t *testing.T) *configpkg.Manager {
	t.Helper()
	mgr, err := configpkg.New(
		configpkg.WithBaseDir("/v"),
		configpkg.WithFS(persistencefs.NewMem()),
	)
	if err != nil {
		t.Fatalf("config.New: %v", err)
	}
	return mgr
}

func newTestRepo(t *testing.T) persistence.Repository {
	t.Helper()
	repo, err := persistence.NewFileRepository(
		persistence.WithFS(persistencefs.NewMem()),
		persistence.WithBaseDir("/sessions"),
	)
	if err != nil {
		t.Fatalf("persistence.NewFileRepository: %v", err)
	}
	return repo
}

func TestWithResolver_SetsField(t *testing.T) {
	var c runnerConfig
	r := fakeResolver{}
	WithResolver(r)(&c)
	assert.Equal(t, r, c.resolver)
}

func TestWithRepository_SetsField(t *testing.T) {
	var c runnerConfig
	repo := newTestRepo(t)
	WithRepository(repo)(&c)
	assert.Same(t, repo, c.repo)
}

func TestWithConfigManager_SetsField(t *testing.T) {
	var c runnerConfig
	mgr := newTestConfigManager(t)
	WithConfigManager(mgr)(&c)
	assert.Same(t, mgr, c.cfgMgr)
}

func TestWithClock_SetsField(t *testing.T) {
	var c runnerConfig
	fixed := time.Date(2026, 5, 12, 9, 0, 0, 0, time.UTC)
	WithClock(func() time.Time { return fixed })(&c)
	assert.Equal(t, fixed, c.clock())
}

func TestWithIDGenerator_SetsField(t *testing.T) {
	var c runnerConfig
	calls := 0
	gen := domain.IDGenerator(func() domain.NodeID { calls++; return domain.NodeID(42) })
	WithIDGenerator(gen)(&c)
	assert.Equal(t, domain.NodeID(42), c.idGen())
	assert.Equal(t, 1, calls)
}

func TestWithInput_SetsField(t *testing.T) {
	var c runnerConfig
	r := strings.NewReader("hello")
	WithInput(r)(&c)
	assert.Same(t, r, c.input)
}

func TestWithOutput_SetsField(t *testing.T) {
	var c runnerConfig
	var buf bytes.Buffer
	WithOutput(&buf)(&c)
	assert.Same(t, &buf, c.output)
}

func TestDefaultRunnerConfig_ClockReturnsUTC(t *testing.T) {
	c := defaultRunnerConfig()
	now := c.clock()
	assert.Equal(t, time.UTC, now.Location())
	// 直近 1 秒以内のはず
	assert.WithinDuration(t, time.Now(), now, time.Second)
}

func TestDefaultRunnerConfig_IDGeneratorIsMonotonic(t *testing.T) {
	c := defaultRunnerConfig()
	ids := []domain.NodeID{c.idGen(), c.idGen(), c.idGen()}
	assert.Equal(t, domain.NodeID(1), ids[0])
	assert.Equal(t, domain.NodeID(2), ids[1])
	assert.Equal(t, domain.NodeID(3), ids[2])
}

func TestDefaultRunnerConfig_InputOutputDefaults(t *testing.T) {
	c := defaultRunnerConfig()
	assert.NotNil(t, c.input)
	assert.NotNil(t, c.output)
}
