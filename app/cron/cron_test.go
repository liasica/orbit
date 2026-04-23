// Copyright (C) orbit. 2025-present.
//
// Created at 2026-04-23, by liasica

package cron

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildDailyReportSpec(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"20:00", "0 20 * * *"},
		{"09:05", "5 9 * * *"},
		{"00:00", "0 0 * * *"},
		{"", ""},
		{"not-a-time", ""},
		{"20:00:00", ""},
	}
	for _, c := range cases {
		got := buildDailyReportSpec(c.in)
		require.Equal(t, c.want, got, "input=%q", c.in)
	}
}
