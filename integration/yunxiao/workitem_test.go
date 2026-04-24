// Copyright (C) orbit. 2025-present.
//
// Created at 2025-11-03, by liasica

package yunxiao

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/liasica/orbit/config/yc"
)

func TestListWorkitemTypes(t *testing.T) {
	testSetup()

	data, err := ListWorkitemTypes(yc.WorkitemCategoryBug)
	require.NoError(t, err)
	require.NotEmpty(t, data)
}

func TestListAllWorkitemTypes(t *testing.T) {
	testSetup()

	data, err := ListAllWorkitemTypes()
	require.NoError(t, err)
	require.NotEmpty(t, data)
}

func TestGetWorkitemTypeFieldConfig(t *testing.T) {
	testSetup()

	data, err := GetWorkitemTypeFieldConfig("37da3a07df4d08aef2e3b393")
	require.NoError(t, err)
	require.NotEmpty(t, data)
}

func TestGetWorkitemWorkflow(t *testing.T) {
	testSetup()

	data, err := GetWorkitemWorkflow("37da3a07df4d08aef2e3b393")
	require.NoError(t, err)
	require.NotEmpty(t, data)
}

func TestGetWorkitem(t *testing.T) {
	testSetup()

	data, err := GetWorkitem("DAUR-8")
	require.NoError(t, err)
	require.NotNil(t, data)
}

func TestCreateWorkitemComment(t *testing.T) {
	testSetup()

	err := CreateWorkitemComment("DAUR-317", "")
	require.NoError(t, err)
}

func TestUpdateWorkitem(t *testing.T) {
	testSetup()

	err := UpdateWorkitem("DAUR-317", map[string]string{
		yc.FieldStatus: "100010",
	})
	require.NoError(t, err)
}

func TestListChangedWorkitems(t *testing.T) {
	testSetup()

	now := time.Now()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	resolvedID := yc.GetWorkflowStatus(yc.WorkitemCategoryTask, yc.WorkflowStatusUnderReview).ID
	require.NotEmpty(t, resolvedID, "未加载到 Resolved 状态 id, 请确认 yunxiao.yaml 已加载")

	items, err := ListChangedWorkitems(yc.WorkitemCategoryTask, []string{resolvedID}, from, now)
	require.NoError(t, err)

	loc, _ := time.LoadLocation("Asia/Shanghai")
	t.Logf("返回 %d 条", len(items))

	for _, w := range items {
		require.NotEmpty(t, w.SerialNumber)
		require.NotEmpty(t, w.Subject)
		t.Logf("  - #%s gmtModified=%s updateStatusAt=%s %s",
			w.SerialNumber,
			time.UnixMilli(w.GmtModified).In(loc).Format(time.DateTime),
			time.UnixMilli(w.UpdateStatusAt).In(loc).Format(time.DateTime),
			w.Subject)
	}
}
