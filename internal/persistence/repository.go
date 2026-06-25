package persistence

import (
	"time"

	"github.com/issy20/chat-grove/internal/domain"
)

// Repository は永続化操作の公開 API。
// 具象実装は [NewFileRepository] で生成される fileRepository (非公開) のみ。
type Repository interface {
	// NewSessionID は新しいセッション ID を生成する (YYYY-MM-DD_<8hex> 形式)。
	NewSessionID() (string, error)

	// SaveSession は Session の最新状態をディスクに同期する (アトミック書き込み)。
	SaveSession(sessionID string, s *domain.Session) error

	// LoadSession はディスクから Session を復元する。
	LoadSession(sessionID string) (*domain.Session, error)

	// DeleteSession はセッションを完全に削除する。
	DeleteSession(sessionID string) error

	// ListSessions は全セッションのサマリを updatedAt 降順で返す。
	ListSessions() ([]SessionSummary, error)

	// Cleanup はポリシーに従って古いセッションを削除し、削除に成功した ID を返す。
	Cleanup(policy CleanupPolicy) ([]string, error)
}

// SessionSummary は ListSessions が返す軽量なメタデータ。
type SessionSummary struct {
	ID        string
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
	NodeCount int
}

// CleanupPolicy は Cleanup の削除条件を表す。
//   - MaxSessions: セッション数の上限。0 = 無制限
//   - MaxAge: updatedAt がこの時間より古いセッションを削除。0 = age 削除をスキップ
type CleanupPolicy struct {
	MaxSessions int
	MaxAge      time.Duration
}
