package persistence

import (
	"errors"
	"fmt"
	"sort"
)

// Cleanup は CleanupPolicy に従って古いセッションを削除する。
//
//   - MaxAge > 0: clock 現在 - updatedAt > MaxAge のセッションを削除
//   - MaxSessions > 0: 残ったセッションのうち、更新時刻が古い順に超過分を削除
//   - 両方 0: 何もせず空スライスを返す (no-op)
//
// 削除は best-effort: 1件失敗しても残りの削除を続行する。最終的に削除に成功した
// セッション ID 一覧 (古い順) を戻り値で返し、失敗があれば失敗 ID 一覧を含む
// エラーを返す (errors.Join)。
func (r *fileRepository) Cleanup(policy CleanupPolicy) ([]string, error) {
	if policy.MaxAge <= 0 && policy.MaxSessions <= 0 {
		return []string{}, nil
	}

	summaries, err := r.ListSessions()
	if err != nil {
		return nil, err
	}

	// 削除対象を集める (重複しないように map → slice 化)
	victims := make(map[string]bool)

	// 1. MaxAge による削除候補
	if policy.MaxAge > 0 {
		now := r.cfg.clock()
		for _, sum := range summaries {
			if now.Sub(sum.UpdatedAt) > policy.MaxAge {
				victims[sum.ID] = true
			}
		}
	}

	// 2. MaxSessions による削除候補 (MaxAge 削除を反映後の残数で判定)
	if policy.MaxSessions > 0 {
		// summaries は updatedAt 降順。残るのは MaxAge 削除されないもの。
		remaining := make([]SessionSummary, 0, len(summaries))
		for _, sum := range summaries {
			if !victims[sum.ID] {
				remaining = append(remaining, sum)
			}
		}
		if len(remaining) > policy.MaxSessions {
			// 古い順に超過分を削除候補へ
			excess := remaining[policy.MaxSessions:]
			for _, sum := range excess {
				victims[sum.ID] = true
			}
		}
	}

	// 削除対象を「更新時刻が古い順」に並べる (テストの期待: 古い順返却)
	ids := make([]string, 0, len(victims))
	for id := range victims {
		ids = append(ids, id)
	}
	updatedAtByID := make(map[string]int) // index in summaries (大きいほど古い)
	for i, sum := range summaries {
		updatedAtByID[sum.ID] = i
	}
	sort.Slice(ids, func(i, j int) bool {
		// summaries は降順なので index が大きいほど古い → 古い順は index 大きい順
		return updatedAtByID[ids[i]] > updatedAtByID[ids[j]]
	})

	// 削除実行 (best-effort)
	deleted := make([]string, 0, len(ids))
	failures := make([]error, 0)
	for _, id := range ids {
		if err := r.DeleteSession(id); err != nil {
			failures = append(failures, fmt.Errorf("delete %s: %w", id, err))
			continue
		}
		deleted = append(deleted, id)
	}
	if len(failures) > 0 {
		return deleted, errors.Join(failures...)
	}
	return deleted, nil
}
