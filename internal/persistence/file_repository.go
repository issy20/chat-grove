package persistence

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/issy20/chat-grove/internal/domain"
	persistencefs "github.com/issy20/chat-grove/internal/persistence/fs"
)

// fileRepository は [Repository] のファイルシステムベースの実装。
// 非公開: 利用者は [NewFileRepository] が返す [Repository] インターフェース経由で扱う。
type fileRepository struct {
	cfg config
}

// NewFileRepository は新しいファイルベースの Repository を生成する。
//
// Option が省略された baseDir は OS / 環境変数から解決される
// ([resolveDefaultBaseDir] 参照)。コンストラクタは <baseDir>/sessions ディレクトリの
// 存在を [os.MkdirAll] 相当 (パーミッション 0700) で保証する。
//
// MkdirAll に失敗した場合は [ErrIO] でラップしたエラーを返す。
func NewFileRepository(opts ...Option) (Repository, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	if cfg.baseDir == "" {
		base, err := resolveDefaultBaseDir(os.Getenv, runtime.GOOS)
		if err != nil {
			return nil, err
		}
		cfg.baseDir = base
	}

	if err := cfg.fs.MkdirAll(sessionsDir(cfg.baseDir), 0o700); err != nil {
		return nil, fmt.Errorf("%w: failed to create sessions dir: %v", ErrIO, err)
	}

	return &fileRepository{cfg: cfg}, nil
}

// NewSessionID は新しい SessionID を生成する。
// 乱数源 (cfg.rand) が必要バイトを返せない場合はそのエラーを伝播。
func (r *fileRepository) NewSessionID() (string, error) {
	return generateID(r.cfg.clock, r.cfg.rand)
}

// SaveSession は Session の最新状態をディスクに同期する。
//
// 流れ:
//  1. validateID で SessionID の安全性を確認
//  2. <baseDir>/sessions/<id>/ と <baseDir>/sessions/<id>/nodes/ を MkdirAll
//  3. 既存の session.json があれば createdAt を読み出して保持 (なければ clock 現在時刻)
//  4. session.json と全 node ファイルを writeAtomic (tmp + rename) で書き込む
//  5. nodes/ 内の既存ファイルで Session に存在しない NodeID のものを削除
//
// すべて事前バリデーション → 状態変更の2段構成で、tmp ファイル残骸はクリーンアップする。
func (r *fileRepository) SaveSession(sessionID string, s *domain.Session) error {
	if err := validateID(sessionID); err != nil {
		return err
	}

	dir := sessionDir(r.cfg.baseDir, sessionID)
	if err := r.cfg.fs.MkdirAll(nodesDir(r.cfg.baseDir, sessionID), 0o700); err != nil {
		return fmt.Errorf("%w: mkdir nodes dir: %v", ErrIO, err)
	}
	_ = dir // explicit naming for clarity

	createdAt, err := r.readCreatedAt(sessionID)
	if err != nil {
		return err
	}
	now := r.cfg.clock()

	// session.json 書き込み
	sd := toSessionDoc(s, sessionID, createdAt, now)
	sdBytes, err := json.MarshalIndent(sd, "", "  ")
	if err != nil {
		return fmt.Errorf("%w: marshal session.json: %v", ErrIO, err)
	}
	if err := writeAtomic(r.cfg.fs, sessionJSONPath(r.cfg.baseDir, sessionID), sdBytes, 0o600); err != nil {
		return err
	}

	// 全ノードを書き込み + 残すべき NodeID を集める
	keep := make(map[string]bool)
	var walkErr error
	_ = s.Walk(func(n *domain.Node) error {
		if walkErr != nil {
			return walkErr
		}
		nd := toNodeDoc(n)
		ndBytes, err := json.MarshalIndent(nd, "", "  ")
		if err != nil {
			walkErr = fmt.Errorf("%w: marshal node_%d.json: %v", ErrIO, n.ID(), err)
			return walkErr
		}
		path := nodeJSONPath(r.cfg.baseDir, sessionID, n.ID())
		if err := writeAtomic(r.cfg.fs, path, ndBytes, 0o600); err != nil {
			walkErr = err
			return walkErr
		}
		keep["node_"+strconv.Itoa(int(n.ID()))+".json"] = true
		return nil
	})
	if walkErr != nil {
		return walkErr
	}

	// 不要 node ファイルの掃除
	entries, err := r.cfg.fs.ReadDir(nodesDir(r.cfg.baseDir, sessionID))
	if err != nil {
		return fmt.Errorf("%w: list nodes dir: %v", ErrIO, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, "node_") || !strings.HasSuffix(name, ".json") {
			continue
		}
		if !keep[name] {
			path := nodesDir(r.cfg.baseDir, sessionID) + string(os.PathSeparator) + name
			if err := r.cfg.fs.Remove(path); err != nil {
				return fmt.Errorf("%w: remove orphan %s: %v", ErrIO, name, err)
			}
		}
	}

	return nil
}

// readCreatedAt は既存の session.json から CreatedAt を読む。
// ファイルが存在しなければ clock 現在時刻を返す (新規セッションの初回保存)。
func (r *fileRepository) readCreatedAt(sessionID string) (time.Time, error) {
	data, err := r.cfg.fs.ReadFile(sessionJSONPath(r.cfg.baseDir, sessionID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, fs.ErrNotExist) {
			return r.cfg.clock(), nil
		}
		return time.Time{}, fmt.Errorf("%w: read existing session.json: %v", ErrIO, err)
	}
	var existing sessionDoc
	if err := json.Unmarshal(data, &existing); err != nil {
		// 既存ファイルが壊れているなら新規扱いとして clock 現在時刻にフォールバック
		return r.cfg.clock(), nil
	}
	return existing.CreatedAt, nil
}

// writeAtomic は指定パスに tmp ファイル経由でアトミックに書き込む。
// rename 失敗時は tmp を best-effort で削除する。
func writeAtomic(filesystem persistencefs.FS, finalPath string, data []byte, perm os.FileMode) error {
	tmp := finalPath + ".tmp"
	if err := filesystem.WriteFile(tmp, data, perm); err != nil {
		return fmt.Errorf("%w: write tmp: %v", ErrIO, err)
	}
	if err := filesystem.Rename(tmp, finalPath); err != nil {
		_ = filesystem.Remove(tmp) // best-effort cleanup
		return fmt.Errorf("%w: rename tmp -> final: %v", ErrIO, err)
	}
	return nil
}

// LoadSession はディスクから Session を完全復元する。
//
//   - validateID で sessionID を検証
//   - session.json を読みパース (不在は ErrNotFound、JSON 不正は ErrCorrupted)
//   - nodes/*.json を全件読み NodeSnapshot を構築
//   - domain.Restore に渡し整合性検証 (失敗は ErrCorrupted)
//   - 復元された Session には Repository の clock を継承させる
func (r *fileRepository) LoadSession(sessionID string) (*domain.Session, error) {
	if err := validateID(sessionID); err != nil {
		return nil, err
	}

	sdBytes, err := r.cfg.fs.ReadFile(sessionJSONPath(r.cfg.baseDir, sessionID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, fs.ErrNotExist) {
			return nil, &NotFoundError{SessionID: sessionID}
		}
		return nil, fmt.Errorf("%w: read session.json: %v", ErrIO, err)
	}
	var sd sessionDoc
	if err := json.Unmarshal(sdBytes, &sd); err != nil {
		return nil, &CorruptedError{SessionID: sessionID, Reason: "session.json: " + err.Error()}
	}

	entries, err := r.cfg.fs.ReadDir(nodesDir(r.cfg.baseDir, sessionID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, fs.ErrNotExist) {
			return nil, &CorruptedError{SessionID: sessionID, Reason: "nodes dir missing"}
		}
		return nil, fmt.Errorf("%w: list nodes dir: %v", ErrIO, err)
	}

	snaps := make([]domain.NodeSnapshot, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, "node_") || !strings.HasSuffix(name, ".json") {
			continue
		}
		path := nodesDir(r.cfg.baseDir, sessionID) + string(os.PathSeparator) + name
		ndBytes, err := r.cfg.fs.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("%w: read %s: %v", ErrIO, name, err)
		}
		var nd nodeDoc
		if err := json.Unmarshal(ndBytes, &nd); err != nil {
			return nil, &CorruptedError{SessionID: sessionID, Reason: name + ": " + err.Error()}
		}
		snap, err := fromNodeDoc(nd)
		if err != nil {
			return nil, &CorruptedError{SessionID: sessionID, Reason: name + ": " + err.Error()}
		}
		snaps = append(snaps, snap)
	}

	session, err := domain.Restore(fromSessionDoc(sd, snaps),
		domain.WithClock(r.cfg.clock),
	)
	if err != nil {
		return nil, &CorruptedError{SessionID: sessionID, Reason: err.Error()}
	}
	return session, nil
}

// DeleteSession はセッションを完全に削除する。
// 不在は ErrNotFound、不正IDは ErrInvalidID、RemoveAll 失敗は ErrIO ラップ。
func (r *fileRepository) DeleteSession(sessionID string) error {
	if err := validateID(sessionID); err != nil {
		return err
	}
	dir := sessionDir(r.cfg.baseDir, sessionID)
	if _, err := r.cfg.fs.Stat(dir); err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, fs.ErrNotExist) {
			return &NotFoundError{SessionID: sessionID}
		}
		return fmt.Errorf("%w: stat session dir: %v", ErrIO, err)
	}
	if err := r.cfg.fs.RemoveAll(dir); err != nil {
		return fmt.Errorf("%w: remove session dir: %v", ErrIO, err)
	}
	return nil
}

// ListSessions は全セッションのサマリを updatedAt 降順で返す。
//   - sessions/ ディレクトリ不在 → 空スライス、エラーなし
//   - 個別 session.json の破損はスキップ（残りを返す）
//   - nodeCount は nodes/ 配下のファイル数を ReadDir で算出 (本体は読まない)
func (r *fileRepository) ListSessions() ([]SessionSummary, error) {
	entries, err := r.cfg.fs.ReadDir(sessionsDir(r.cfg.baseDir))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, fs.ErrNotExist) {
			return []SessionSummary{}, nil
		}
		return nil, fmt.Errorf("%w: list sessions dir: %v", ErrIO, err)
	}

	out := make([]SessionSummary, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		id := e.Name()
		summary, ok := r.readSummary(id)
		if !ok {
			continue
		}
		out = append(out, summary)
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out, nil
}

// readSummary は <id> のサマリを構築する。session.json 不在/破損は (zero, false) を返す。
func (r *fileRepository) readSummary(id string) (SessionSummary, bool) {
	data, err := r.cfg.fs.ReadFile(sessionJSONPath(r.cfg.baseDir, id))
	if err != nil {
		return SessionSummary{}, false
	}
	var sd sessionDoc
	if err := json.Unmarshal(data, &sd); err != nil {
		return SessionSummary{}, false
	}
	count := 0
	if entries, err := r.cfg.fs.ReadDir(nodesDir(r.cfg.baseDir, id)); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if strings.HasPrefix(name, "node_") && strings.HasSuffix(name, ".json") {
				count++
			}
		}
	}
	return SessionSummary{
		ID:        sd.ID,
		Title:     sd.Title,
		CreatedAt: sd.CreatedAt,
		UpdatedAt: sd.UpdatedAt,
		NodeCount: count,
	}, true
}

// Cleanup は cleanup.go で実装されている。
