package migrate

import (
	"testing"

	"github.com/issy20/chat-grove/internal/config/keychain"
	"github.com/issy20/chat-grove/internal/persistence/fs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupOldDir は mem FS 上に oldDir を作り、配下に与えられたファイルを書き込む。
func writeFile(t *testing.T, mem fs.FS, path string, data string) {
	t.Helper()
	require.NoError(t, mem.WriteFile(path, []byte(data), 0o600))
}

func TestMigrateDir_NewAlreadyExists_NoOp(t *testing.T) {
	mem := fs.NewMem()
	require.NoError(t, mem.MkdirAll("/root/veer", 0o700))
	writeFile(t, mem, "/root/veer/config.json", "old")
	require.NoError(t, mem.MkdirAll("/root/chat-grove", 0o700))
	writeFile(t, mem, "/root/chat-grove/config.json", "new")

	migrated, err := MigrateDir(mem, "/root/veer", "/root/chat-grove")
	require.NoError(t, err)
	assert.False(t, migrated, "新ディレクトリが既存なら移行しない")

	// 旧ディレクトリは温存され、新は上書きされない
	got, err := mem.ReadFile("/root/chat-grove/config.json")
	require.NoError(t, err)
	assert.Equal(t, "new", string(got))
	_, err = mem.Stat("/root/veer")
	require.NoError(t, err, "旧ディレクトリは残る")
}

func TestMigrateDir_OldMissing_NoOp(t *testing.T) {
	mem := fs.NewMem()
	require.NoError(t, mem.MkdirAll("/root", 0o700))

	migrated, err := MigrateDir(mem, "/root/veer", "/root/chat-grove")
	require.NoError(t, err)
	assert.False(t, migrated, "旧ディレクトリが無ければ移行しない")
	_, err = mem.Stat("/root/chat-grove")
	assert.Error(t, err, "新ディレクトリは作られない")
}

func TestMigrateDir_MovesSingleFile(t *testing.T) {
	mem := fs.NewMem()
	require.NoError(t, mem.MkdirAll("/root/veer", 0o700))
	writeFile(t, mem, "/root/veer/config.json", `{"version":1}`)

	migrated, err := MigrateDir(mem, "/root/veer", "/root/chat-grove")
	require.NoError(t, err)
	assert.True(t, migrated)

	got, err := mem.ReadFile("/root/chat-grove/config.json")
	require.NoError(t, err)
	assert.Equal(t, `{"version":1}`, string(got), "内容が保持される")
}

func TestMigrateDir_MovesNestedTree(t *testing.T) {
	mem := fs.NewMem()
	require.NoError(t, mem.MkdirAll("/root/veer/sessions", 0o700))
	writeFile(t, mem, "/root/veer/config.json", "cfg")
	writeFile(t, mem, "/root/veer/sessions/2026_abc.json", "session-data")

	migrated, err := MigrateDir(mem, "/root/veer", "/root/chat-grove")
	require.NoError(t, err)
	assert.True(t, migrated)

	cfg, err := mem.ReadFile("/root/chat-grove/config.json")
	require.NoError(t, err)
	assert.Equal(t, "cfg", string(cfg))

	sess, err := mem.ReadFile("/root/chat-grove/sessions/2026_abc.json")
	require.NoError(t, err)
	assert.Equal(t, "session-data", string(sess), "ネストしたファイルも移動する")
}

func TestMigrateDir_RemovesOldAfterMove(t *testing.T) {
	mem := fs.NewMem()
	require.NoError(t, mem.MkdirAll("/root/veer", 0o700))
	writeFile(t, mem, "/root/veer/config.json", "x")

	migrated, err := MigrateDir(mem, "/root/veer", "/root/chat-grove")
	require.NoError(t, err)
	assert.True(t, migrated)

	_, err = mem.Stat("/root/veer")
	assert.Error(t, err, "移行後に旧ディレクトリは消える")
}

func TestMigrateDir_OldIsFile_NoOp(t *testing.T) {
	mem := fs.NewMem()
	require.NoError(t, mem.MkdirAll("/root", 0o700))
	writeFile(t, mem, "/root/veer", "not a dir")

	migrated, err := MigrateDir(mem, "/root/veer", "/root/chat-grove")
	require.NoError(t, err)
	assert.False(t, migrated, "旧パスがファイルなら移行しない")
}

func TestMigrateKeys_CopiesAndDeletes(t *testing.T) {
	src := keychain.NewMem()
	dst := keychain.NewMem()
	require.NoError(t, src.Set("claude", "sk-ant-old"))

	n, err := MigrateKeys(src, dst, []string{"claude", "openai"})
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	got, err := dst.Get("claude")
	require.NoError(t, err)
	assert.Equal(t, "sk-ant-old", got, "dst にコピーされる")

	_, err = src.Get("claude")
	assert.ErrorIs(t, err, keychain.ErrNotInKeychain, "src からは削除される")
}

func TestMigrateKeys_SkipsWhenDstHasKey(t *testing.T) {
	src := keychain.NewMem()
	dst := keychain.NewMem()
	require.NoError(t, src.Set("claude", "sk-old"))
	require.NoError(t, dst.Set("claude", "sk-new"))

	n, err := MigrateKeys(src, dst, []string{"claude"})
	require.NoError(t, err)
	assert.Equal(t, 0, n, "dst に既存なら移行しない")

	got, _ := dst.Get("claude")
	assert.Equal(t, "sk-new", got, "dst は上書きされない")
}

func TestMigrateKeys_SkipsMissingInSrc(t *testing.T) {
	src := keychain.NewMem()
	dst := keychain.NewMem()

	n, err := MigrateKeys(src, dst, []string{"claude", "openai", "gemini"})
	require.NoError(t, err)
	assert.Equal(t, 0, n, "src に無いキーはスキップ")
}
