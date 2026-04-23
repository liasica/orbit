// Copyright (C) orbit. 2025-present.
//
// Created at 2026-04-23, by liasica

package service

import (
	"testing"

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
