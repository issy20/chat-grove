package persistence_test

import (
	"fmt"
	"time"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/persistence"
	"github.com/issy20/chat-grove/internal/persistence/fs"
)

// セッションを作成・保存・再ロードする典型的フローの例。
func Example() {
	memfs := fs.NewMem()
	clock := func() time.Time {
		return time.Date(2026, 5, 5, 10, 0, 0, 0, time.UTC)
	}
	repo, err := persistence.NewFileRepository(
		persistence.WithBaseDir("/example"),
		persistence.WithFS(memfs),
		persistence.WithClock(clock),
	)
	if err != nil {
		panic(err)
	}

	s, err := domain.NewSession("機械学習",
		domain.WithClock(clock),
		domain.WithIDGenerator(func() func() domain.NodeID {
			var c domain.NodeID
			return func() domain.NodeID { c++; return c }
		}()),
	)
	if err != nil {
		panic(err)
	}
	if _, err := s.Dive("教師あり学習"); err != nil {
		panic(err)
	}

	if err := repo.SaveSession("demo-id", s); err != nil {
		panic(err)
	}

	loaded, err := repo.LoadSession("demo-id")
	if err != nil {
		panic(err)
	}
	fmt.Println(loaded.Title())
	fmt.Println(loaded.CurrentNode().Title())

	// Output:
	// 機械学習
	// 教師あり学習
}
