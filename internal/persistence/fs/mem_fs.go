package fs

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// MemFS は in-memory な [FS] 実装。テスト時に注入することで実 I/O ゼロで
// 永続化レイヤを検証できる。スレッドセーフ。
//
// 内部実装の概要:
//   - files: ファイルパス → 内容 + 更新時刻
//   - dirs: ディレクトリパスの集合（ルート "/" は常に存在）
//   - すべてのパスは [filepath.Clean] で正規化してキーにする
type MemFS struct {
	mu    sync.RWMutex
	files map[string]*memFile
	dirs  map[string]bool
}

type memFile struct {
	data    []byte
	modTime time.Time
}

// NewMem は空の MemFS を生成する（ルート "/" のみが存在）。
func NewMem() *MemFS {
	return &MemFS{
		files: make(map[string]*memFile),
		dirs:  map[string]bool{"/": true},
	}
}

func (m *MemFS) clean(path string) string {
	return filepath.Clean(path)
}

func (m *MemFS) ReadFile(path string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	p := m.clean(path)
	f, ok := m.files[p]
	if !ok {
		return nil, &os.PathError{Op: "open", Path: path, Err: os.ErrNotExist}
	}
	out := make([]byte, len(f.data))
	copy(out, f.data)
	return out, nil
}

func (m *MemFS) WriteFile(path string, data []byte, _ os.FileMode) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	p := m.clean(path)
	parent := filepath.Dir(p)
	if !m.dirs[parent] {
		return &os.PathError{Op: "open", Path: path, Err: os.ErrNotExist}
	}
	if m.dirs[p] {
		return &os.PathError{Op: "open", Path: path, Err: fmt.Errorf("is a directory")}
	}
	buf := make([]byte, len(data))
	copy(buf, data)
	m.files[p] = &memFile{data: buf, modTime: time.Now()}
	return nil
}

func (m *MemFS) Mkdir(path string, _ os.FileMode) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	p := m.clean(path)
	parent := filepath.Dir(p)
	if !m.dirs[parent] {
		return &os.PathError{Op: "mkdir", Path: path, Err: os.ErrNotExist}
	}
	if _, isFile := m.files[p]; isFile {
		return &os.PathError{Op: "mkdir", Path: path, Err: os.ErrExist}
	}
	m.dirs[p] = true
	return nil
}

func (m *MemFS) MkdirAll(path string, _ os.FileMode) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	p := m.clean(path)
	// ancestor チェイン: /a/b/c → ["/", "/a", "/a/b", "/a/b/c"]
	parts := splitAll(p)
	current := ""
	for _, seg := range parts {
		if seg == "/" {
			current = "/"
			continue
		}
		if current == "/" {
			current = "/" + seg
		} else {
			current = current + "/" + seg
		}
		if _, isFile := m.files[current]; isFile {
			return &os.PathError{
				Op: "mkdir", Path: current,
				Err: fmt.Errorf("not a directory"),
			}
		}
		m.dirs[current] = true
	}
	return nil
}

// splitAll は "/a/b/c" → ["/", "a", "b", "c"] に分解する。
// 単純化のため "/" 区切り前提（filepath.Clean 後はこの形になる）。
func splitAll(p string) []string {
	if p == "/" {
		return []string{"/"}
	}
	out := []string{"/"}
	out = append(out, strings.Split(strings.TrimPrefix(p, "/"), "/")...)
	return out
}

func (m *MemFS) Remove(path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	p := m.clean(path)
	if _, ok := m.files[p]; ok {
		delete(m.files, p)
		return nil
	}
	if m.dirs[p] {
		// dir はサブ要素を持つ場合は失敗
		if m.hasChildren(p) {
			return &os.PathError{Op: "remove", Path: path,
				Err: fmt.Errorf("directory not empty")}
		}
		delete(m.dirs, p)
		return nil
	}
	return &os.PathError{Op: "remove", Path: path, Err: os.ErrNotExist}
}

// hasChildren は dir 配下に子要素 (ファイル or サブディレクトリ) があるかを返す。
// 呼び出しは [Remove] からのみで、dir != "/" が呼び出し側で保証されている前提。
func (m *MemFS) hasChildren(dir string) bool {
	prefix := dir + "/"
	for f := range m.files {
		if strings.HasPrefix(f, prefix) {
			return true
		}
	}
	for d := range m.dirs {
		if strings.HasPrefix(d, prefix) {
			return true
		}
	}
	return false
}

func (m *MemFS) RemoveAll(path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	p := m.clean(path)
	if p == "/" {
		// ルートの全削除はサポートしない（テストでも使わない想定）
		return &os.PathError{Op: "removeall", Path: path,
			Err: fmt.Errorf("cannot remove root")}
	}
	prefix := p + "/"
	for f := range m.files {
		if f == p || strings.HasPrefix(f, prefix) {
			delete(m.files, f)
		}
	}
	for d := range m.dirs {
		if d == p || strings.HasPrefix(d, prefix) {
			delete(m.dirs, d)
		}
	}
	return nil
}

func (m *MemFS) ReadDir(path string) ([]DirEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	p := m.clean(path)
	if _, isFile := m.files[p]; isFile {
		return nil, &os.PathError{Op: "open", Path: path,
			Err: fmt.Errorf("not a directory")}
	}
	if !m.dirs[p] {
		return nil, &os.PathError{Op: "open", Path: path, Err: os.ErrNotExist}
	}
	out := []DirEntry{}
	for f := range m.files {
		if filepath.Dir(f) == p {
			out = append(out, entry{name: filepath.Base(f), isDir: false})
		}
	}
	for d := range m.dirs {
		if d == p {
			continue
		}
		if filepath.Dir(d) == p {
			out = append(out, entry{name: filepath.Base(d), isDir: true})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out, nil
}

func (m *MemFS) Rename(oldpath, newpath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	oldP := m.clean(oldpath)
	newP := m.clean(newpath)

	if f, ok := m.files[oldP]; ok {
		newParent := filepath.Dir(newP)
		if !m.dirs[newParent] {
			return &os.PathError{Op: "rename", Path: newpath, Err: os.ErrNotExist}
		}
		delete(m.files, oldP)
		// 既存のファイルがあれば上書きする
		m.files[newP] = f
		return nil
	}
	if m.dirs[oldP] {
		// 簡易実装: ディレクトリの rename はサポートしない（永続化層の用途では未使用）
		return &os.PathError{Op: "rename", Path: oldpath,
			Err: fmt.Errorf("directory rename not supported")}
	}
	return &os.PathError{Op: "rename", Path: oldpath, Err: os.ErrNotExist}
}

func (m *MemFS) Stat(path string) (FileInfo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	p := m.clean(path)
	if f, ok := m.files[p]; ok {
		return info{
			name:    filepath.Base(p),
			size:    int64(len(f.data)),
			modTime: f.modTime,
			isDir:   false,
		}, nil
	}
	if m.dirs[p] {
		return info{
			name:  filepath.Base(p),
			isDir: true,
		}, nil
	}
	return nil, &os.PathError{Op: "stat", Path: path, Err: os.ErrNotExist}
}
