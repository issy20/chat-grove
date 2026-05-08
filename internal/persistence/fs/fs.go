package fs

import (
	"os"
	"time"
)

// FS はファイルシステム操作を抽象化するインターフェース。
// 本番では [NewOS] (os パッケージへの薄いラッパ) を使い、テストでは [NewMem]
// による in-memory 実装を注入する。
//
// パスは absolute 前提（"/" 始まり）で、内部で filepath.Clean により正規化される。
type FS interface {
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte, perm os.FileMode) error
	Mkdir(path string, perm os.FileMode) error
	MkdirAll(path string, perm os.FileMode) error
	Remove(path string) error
	RemoveAll(path string) error
	ReadDir(path string) ([]DirEntry, error)
	Rename(oldpath, newpath string) error
	Stat(path string) (FileInfo, error)
}

// DirEntry は [FS.ReadDir] が返すエントリ情報。
type DirEntry interface {
	Name() string
	IsDir() bool
}

// FileInfo は [FS.Stat] が返すファイル情報。
type FileInfo interface {
	Name() string
	Size() int64
	ModTime() time.Time
	IsDir() bool
}

// entry / info は DirEntry / FileInfo の最小実装。
// memFS / osFS の両方から再利用される package-private 型。
type entry struct {
	name  string
	isDir bool
}

func (e entry) Name() string { return e.name }
func (e entry) IsDir() bool  { return e.isDir }

type info struct {
	name    string
	size    int64
	modTime time.Time
	isDir   bool
}

func (i info) Name() string       { return i.name }
func (i info) Size() int64        { return i.size }
func (i info) ModTime() time.Time { return i.modTime }
func (i info) IsDir() bool        { return i.isDir }
