package domain_test

import (
	"fmt"

	"github.com/issy20/chat-grove/internal/domain"
)

// 知識ツリーを構築し、ノードにメモを追加してから走査する典型的なフローの例。
func Example() {
	s, err := domain.NewSession("機械学習")
	if err != nil {
		panic(err)
	}

	supervised, _ := s.Dive("教師あり学習")
	supervised.SetMemo("線形回帰と決定木を優先的に深掘りする")

	_, _ = s.Dive("線形回帰")
	_, _ = s.Branch("決定木")

	s.GoToRoot()
	_, _ = s.Dive("教師なし学習")

	_ = s.Walk(func(n *domain.Node) error {
		indent := ""
		path, _ := s.Path(n.ID())
		for i := 1; i < len(path); i++ {
			indent += "  "
		}
		fmt.Printf("%s- %s\n", indent, n.Title())
		return nil
	})

	// Output:
	// - 機械学習
	//   - 教師あり学習
	//     - 線形回帰
	//     - 決定木
	//   - 教師なし学習
}
