package api

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLimitConfigResolve(t *testing.T) {
	cfg := LimitConfig{Default: 100, Max: 1000}
	testcases := []struct {
		name      string
		requested *uint64
		expected  uint64
	}{
		{"unset", nil, 100},
		{"zero", uint64Ptr(0), 100},
		{"one", uint64Ptr(1), 1},
		{"below default", uint64Ptr(50), 50},
		{"above default", uint64Ptr(500), 500},
		{"at max", uint64Ptr(1000), 1000},
		{"above max", uint64Ptr(1001), 1000},
		{"max uint64", uint64Ptr(math.MaxUint64), 1000},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, cfg.Resolve(tc.requested))
		})
	}
}

func TestLimitConfigResolveDefaultAboveMax(t *testing.T) {
	cfg := LimitConfig{Default: 2000, Max: 1000}
	require.Equal(t, uint64(1000), cfg.Resolve(nil))
}

func TestLimitConfigValidate(t *testing.T) {
	require.NoError(t, LimitConfig{Default: 100, Max: 1000}.Validate())
	require.NoError(t, LimitConfig{Default: 2000, Max: 1000}.Validate())
	require.ErrorContains(t, LimitConfig{Default: 0, Max: 1000}.Validate(), "default limit")
	require.ErrorContains(t, LimitConfig{Default: 100, Max: 0}.Validate(), "max limit")
	require.ErrorContains(t, LimitConfig{}.Validate(), "default limit")
}

func TestLimitsValidate(t *testing.T) {
	valid := Limits{
		Blocks:       LimitConfig{Default: 100, Max: 1000},
		Transactions: LimitConfig{Default: 1000, Max: 10000},
		Accounts:     LimitConfig{Default: 100, Max: 1000},
		Assets:       LimitConfig{Default: 100, Max: 1000},
		Balances:     LimitConfig{Default: 1000, Max: 10000},
		Applications: LimitConfig{Default: 100, Max: 1000},
		Boxes:        LimitConfig{Default: 1000, Max: 10000},
	}
	require.NoError(t, valid.Validate())

	testcases := []struct {
		name   string
		mutate func(*Limits)
	}{
		{"blocks default zero", func(l *Limits) { l.Blocks.Default = 0 }},
		{"blocks max zero", func(l *Limits) { l.Blocks.Max = 0 }},
		{"transactions default zero", func(l *Limits) { l.Transactions.Default = 0 }},
		{"transactions max zero", func(l *Limits) { l.Transactions.Max = 0 }},
		{"accounts default zero", func(l *Limits) { l.Accounts.Default = 0 }},
		{"accounts max zero", func(l *Limits) { l.Accounts.Max = 0 }},
		{"assets default zero", func(l *Limits) { l.Assets.Default = 0 }},
		{"assets max zero", func(l *Limits) { l.Assets.Max = 0 }},
		{"balances default zero", func(l *Limits) { l.Balances.Default = 0 }},
		{"balances max zero", func(l *Limits) { l.Balances.Max = 0 }},
		{"applications default zero", func(l *Limits) { l.Applications.Default = 0 }},
		{"applications max zero", func(l *Limits) { l.Applications.Max = 0 }},
		{"boxes default zero", func(l *Limits) { l.Boxes.Default = 0 }},
		{"boxes max zero", func(l *Limits) { l.Boxes.Max = 0 }},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			l := valid
			tc.mutate(&l)
			require.Error(t, l.Validate())
		})
	}
}
