// Copyright (C) orbit. 2025-present.
//
// Created at 2025-10-31, by liasica

package yunxiao

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	devops "github.com/alibabacloud-go/devops-20210625/v5/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/bytedance/sonic"

	"github.com/liasica/orbit/config/yc"
	"github.com/liasica/orbit/integration/yunxiao/entity"
)

// IsWorkitemIdentifier 判断字符串是否是 workitemIDentifier
// 如果字符串是 hexadecimal string, 则认为是 workitemIDentifier, 否则调用 GetWorkitemInfo 接口获取 workitemIDentifier
func IsWorkitemIdentifier(str string) bool {
	// 允许大写和小写，且长度为偶数
	matched, _ := regexp.MatchString("^[0-9a-fA-F]+$", str)
	return matched && len(str)%2 == 0
}

// ListAllWorkitemTypes - 获取组织下所有工作项类型列表
// https://help.aliyun.com/zh/yunxiao/developer-reference/listallworkitemtypes
func ListAllWorkitemTypes() (data []entity.WorkitemType, err error) {
	_, err = instance.client.R().
		SetPathParam("organizationId", instance.organizationID).
		SetPathParam("id", instance.projectID).
		SetQueryParam("categories", "Bug,Task").
		SetResult(&data).
		Get("/oapi/v1/projex/organizations/{organizationId}/workitemTypes")

	return
}

// ListWorkitemTypes 获取工作项类型列表
// https://help.aliyun.com/zh/yunxiao/developer-reference/listworkitemtypes
func ListWorkitemTypes(category yc.WorkitemCategory) (data []entity.WorkitemType, err error) {
	_, err = instance.client.R().
		SetPathParam("organizationId", instance.organizationID).
		SetPathParam("id", instance.projectID).
		SetQueryParam("category", category.String()).
		SetResult(&data).
		Get("/oapi/v1/projex/organizations/{organizationId}/projects/{id}/workitemTypes")

	return
}

// GetWorkitemTypeFieldConfig 获取工作项类型字段配置
// https://help.aliyun.com/zh/yunxiao/developer-reference/getworkitemtypefieldconfig
func GetWorkitemTypeFieldConfig(workitemTypeID string) (data []entity.Field, err error) {
	_, err = instance.client.R().
		SetPathParam("organizationId", instance.organizationID).
		SetPathParam("projectId", instance.projectID).
		SetPathParam("id", workitemTypeID).
		SetResult(&data).
		Get("/oapi/v1/projex/organizations/{organizationId}/projects/{projectId}/workitemTypes/{id}/fields")

	return
}

// GetWorkitemWorkflow 获取工作项工作流信息
func GetWorkitemWorkflow(workitemTypeID string) (data entity.Workflow, err error) {
	_, err = instance.client.R().
		SetPathParam("organizationId", instance.organizationID).
		SetPathParam("projectId", instance.projectID).
		SetPathParam("id", workitemTypeID).
		SetResult(&data).
		Get("/oapi/v1/projex/organizations/{organizationId}/projects/{projectId}/workitemTypes/{id}/workflows")

	return
}

// GetWorkitem 获取工作项
// https://help.aliyun.com/zh/yunxiao/developer-reference/getworkitem
func GetWorkitem(workitemID string) (data *entity.Workitem, err error) {
	data = new(entity.Workitem)
	_, err = instance.client.R().
		SetPathParam("organizationId", instance.organizationID).
		SetPathParam("id", workitemID).
		SetResult(data).
		Get("/oapi/v1/projex/organizations/{organizationId}/workitems/{id}")

	return
}

// CreateWorkitemComment 创建工作项评论
// https://help.aliyun.com/zh/yunxiao/developer-reference/createworkitemcomment
func CreateWorkitemComment(workitemID, content string) (err error) {
	_, err = instance.client.R().
		SetPathParam("organizationId", instance.organizationID).
		SetPathParam("id", workitemID).
		SetBody(map[string]any{
			"content": content,
		}).
		Post("/oapi/v1/projex/organizations/{organizationId}/workitems/{id}/comments")

	return
}

// UpdateWorkitem 更新工作项
func UpdateWorkitem(workitemID string, body map[string]string) (err error) {
	_, err = instance.client.R().
		SetPathParam("organizationId", instance.organizationID).
		SetPathParam("id", workitemID).
		SetBody(body).
		Put("/oapi/v1/projex/organizations/{organizationId}/workitems/{id}")

	return
}

// ListChangedWorkitems 列出状态更新时间落在 [from, to] 且状态在 statusIDs 范围内的工作项
func ListChangedWorkitems(category yc.WorkitemCategory, statusIDs []string, from time.Time, to time.Time) ([]*entity.Workitem, error) {
	if len(statusIDs) == 0 {
		return nil, nil
	}

	conditions, err := buildListWorkitemsConditions(statusIDs, from, to)
	if err != nil {
		return nil, fmt.Errorf("构造查询条件失败: %w", err)
	}

	var (
		items     []*entity.Workitem
		nextToken string
	)

	for {
		req := (&devops.ListWorkitemsRequest{}).
			SetCategory(category.String()).
			SetSpaceType("Project").
			SetSpaceIdentifier(instance.projectID).
			SetConditions(conditions).
			SetMaxResults("50")

		if nextToken != "" {
			req.SetNextToken(nextToken)
		}

		resp, snagErr := instance.sdk.ListWorkitems(&instance.organizationID, req)
		if snagErr != nil {
			return nil, fmt.Errorf("调用云效 ListWorkitems 失败: %w", snagErr)
		}

		if resp == nil || resp.Body == nil {
			return nil, errors.New("云效 ListWorkitems 响应为空")
		}

		if resp.Body.Success != nil && !*resp.Body.Success {
			return nil, fmt.Errorf("云效 ListWorkitems 返回错误: %s", tea.StringValue(resp.Body.ErrorMsg))
		}

		for _, w := range resp.Body.Workitems {
			items = append(items, mapListedWorkitem(w))
		}

		if resp.Body.NextToken == nil || *resp.Body.NextToken == "" {
			break
		}

		nextToken = *resp.Body.NextToken
	}

	return items, nil
}

// buildListWorkitemsConditions 构造 ListWorkitems 条件 JSON
// dateTime BETWEEN 使用 value=[起始字符串] + 独立 toValue=结束字符串, 日期格式 "YYYY-MM-DD HH:MM:SS"
func buildListWorkitemsConditions(statusIDs []string, from, to time.Time) (string, error) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return "", fmt.Errorf("加载时区失败: %w", err)
	}

	fromStr := from.In(loc).Format(time.DateTime)
	toStr := to.In(loc).Format(time.DateTime)

	conditions := map[string]any{
		"conditionGroups": [][]map[string]any{
			{
				{
					"fieldIdentifier": "status",
					"className":       "status",
					"format":          "list",
					"operator":        "CONTAINS",
					"value":           statusIDs,
					"toValue":         nil,
				},
				{
					"fieldIdentifier": "updateStatusAt",
					"className":       "dateTime",
					"format":          "input",
					"operator":        "BETWEEN",
					"value":           []string{fromStr},
					"toValue":         toStr,
				},
			},
		},
	}

	b, snagErr := sonic.Marshal(conditions)
	if snagErr != nil {
		return "", snagErr
	}

	return string(b), nil
}

// mapListedWorkitem 把 SDK 响应中的 Workitem 子结构映射到 entity.Workitem
func mapListedWorkitem(w *devops.ListWorkitemsResponseBodyWorkitems) *entity.Workitem {
	if w == nil {
		return nil
	}

	result := &entity.Workitem{
		ID:             tea.StringValue(w.Identifier),
		SerialNumber:   tea.StringValue(w.SerialNumber),
		Subject:        tea.StringValue(w.Subject),
		CategoryID:     yc.WorkitemCategory(tea.StringValue(w.CategoryIdentifier)),
		LogicalStatus:  tea.StringValue(w.LogicalStatus),
		UpdateStatusAt: tea.Int64Value(w.UpdateStatusAt),
		GmtCreate:      tea.Int64Value(w.GmtCreate),
		GmtModified:    tea.Int64Value(w.GmtModified),
		Status: &entity.Status{
			ID:   tea.StringValue(w.StatusIdentifier),
			Name: tea.StringValue(w.Status),
		},
	}

	return result
}
