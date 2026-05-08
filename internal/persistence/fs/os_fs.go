package fs

import (
	"os"
)

// OSFS は本番用の [FS] 実装。各メソッドは対応する os パッケージの関数に委譲する。
type OSFS struct{}

// NewOS は本番用の OS ファイルシステム実装を生成する。
func NewOS() *OSFS { return &OSFS{} }

func (OSFS) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (OSFS) WriteFile(path string, data []byte, perm os.FileMode) error {
	return os.WriteFile(path, data, perm)
}

func (OSFS) Mkdir(path string, perm os.FileMode) error {
	return os.Mkdir(path, perm)
}

func (OSFS) MkdirAll(path string, perm os.FileMode) error {
	return os.MkdirAll(path, perm)
}

func (OSFS) Remove(path string) error {
	return os.Remove(path)
}

func (OSFS) RemoveAll(path string) error {
	return os.RemoveAll(path)
}

func (OSFS) ReadDir(path string) ([]DirEntry, error) {
	src, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]DirEntry, len(src))
	for i, e := range src {
		out[i] = entry{name: e.Name(), isDir: e.IsDir()}
	}
	return out, nil
}

func (OSFS) Rename(oldpath, newpath string) error {
	return os.Rename(oldpath, newpath)
}

func (OSFS) Stat(path string) (FileInfo, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	return info{
		name:    st.Name(),
		size:    st.Size(),
		modTime: st.ModTime(),
		isDir:   st.IsDir(),
	}, nil
}
