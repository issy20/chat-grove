package tui

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestComputeLayout_BelowMinimum(t *testing.T) {
	cases := []struct {
		w, h int
	}{
		{79, 24},
		{80, 23},
		{40, 10},
	}
	for _, tc := range cases {
		_, err := computeLayout(tc.w, tc.h)
		assert.True(t, errors.Is(err, errTooSmall), "w=%d h=%d", tc.w, tc.h)
	}
}

func TestComputeLayout_MinimumSize(t *testing.T) {
	p, err := computeLayout(80, 24)
	require.NoError(t, err)
	// 各ペインのサイズ合計は端末を超えない
	assert.LessOrEqual(t, p.Tree.Width+p.Chat.Width, 80)
	// 中央分割が左 38% (= 30 cols)
	assert.GreaterOrEqual(t, p.Tree.Width, 30)
	// 右ペインは少なくとも 40 cols
	assert.GreaterOrEqual(t, p.Chat.Width, 40)
}

func TestComputeLayout_TypicalSize(t *testing.T) {
	p, err := computeLayout(120, 40)
	require.NoError(t, err)
	// 左 (38%) と右 (62%) の比率
	assert.Equal(t, 120, p.Tree.Width+p.Chat.Width)
	assert.InDelta(t, 45, p.Tree.Width, 2) // ≈ 38% of 120
	// 高さ: タイトル 1 + ステータス 1 = 38 を上下分割
	innerH := 40 - 2
	assert.Equal(t, innerH, p.Tree.Height+p.Memo.Height)
	assert.Equal(t, innerH, p.Chat.Height+p.Input.Height)
	// 7:3 比率 (tree:memo, chat:input)
	assert.Greater(t, p.Tree.Height, p.Memo.Height)
	assert.Greater(t, p.Chat.Height, p.Input.Height)
}

func TestComputeLayout_LargeSize(t *testing.T) {
	p, err := computeLayout(200, 60)
	require.NoError(t, err)
	assert.Equal(t, 200, p.Tree.Width+p.Chat.Width)
	assert.Equal(t, 58, p.Tree.Height+p.Memo.Height)
}

func TestComputeLayout_PaneOrigins(t *testing.T) {
	p, err := computeLayout(120, 40)
	require.NoError(t, err)
	// 左カラム: X=0、tree が上 (Y=1: タイトルバー分)、memo がその下
	assert.Equal(t, 0, p.Tree.X)
	assert.Equal(t, 0, p.Memo.X)
	assert.Equal(t, 1, p.Tree.Y)
	assert.Equal(t, p.Tree.Y+p.Tree.Height, p.Memo.Y)
	// 右カラム: X=Tree.Width、chat / input
	assert.Equal(t, p.Tree.Width, p.Chat.X)
	assert.Equal(t, p.Tree.Width, p.Input.X)
	assert.Equal(t, 1, p.Chat.Y)
	assert.Equal(t, p.Chat.Y+p.Chat.Height, p.Input.Y)
}
