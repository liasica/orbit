// Copyright (C) orbit. 2025-present.
//
// Created at 2026-04-23, by liasica

package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/liasica/orbit/integration/yunxiao/entity"
)

func TestJoinLinesEmpty(t *testing.T) {
	require.Equal(t, "今日无", joinLines(nil))
	require.Equal(t, "今日无", joinLines([]*entity.Workitem{}))
	require.Equal(t, "今日无", joinLines([]*entity.Workitem{nil}))
}

func TestFormatLine(t *testing.T) {
	w := &entity.Workitem{
		SerialNumber: "AUR-123",
		Subject:      "修复订单状态",
	}
	got := formatLine(w)
	want := "- [#AUR-123 修复订单状态](https://devops.aliyun.com/projex/bug/AUR-123)"
	require.Equal(t, want, got)
}

func TestJoinLinesMulti(t *testing.T) {
	items := []*entity.Workitem{
		{SerialNumber: "A-1", Subject: "甲"},
		{SerialNumber: "B-2", Subject: "乙"},
	}
	got := joinLines(items)
	want := "- [#A-1 甲](https://devops.aliyun.com/projex/bug/A-1)\n" +
		"- [#B-2 乙](https://devops.aliyun.com/projex/bug/B-2)"
	require.Equal(t, want, got)
}

func TestIsSameDate(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	a := time.Date(2026, 4, 23, 23, 59, 0, 0, loc)
	b := time.Date(2026, 4, 23, 0, 0, 0, 0, loc)
	c := time.Date(2026, 4, 24, 0, 0, 0, 0, loc)
	require.True(t, isSameDate(a, b))
	require.False(t, isSameDate(a, c))
}

// 需要真实配置 + 真实数据库 + 真实云效 + 真实飞书群
// 执行: go test ./app/service/ -run TestDailyReportRunEndToEnd -v
func TestDailyReportRunEndToEnd(t *testing.T) {
	testSetup()

	NewDailyReport().Run()
}
