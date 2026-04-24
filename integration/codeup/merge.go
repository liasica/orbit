// Copyright (C) orbit. 2025-present.
//
// Created at 2025-10-31, by liasica

package codeup

import "time"

type MergeEvent struct {
	User             MergeUser             `json:"user,omitempty"`
	Version          string                `json:"version,omitempty"`
	ObjectKind       string                `json:"object_kind,omitempty"`
	ObjectAttributes MergeObjectAttributes `json:"object_attributes,omitempty"`
	Repository       MergeRepository       `json:"repository,omitempty"`
}

type MergeUser struct {
	AliyunPk  string `json:"aliyun_pk,omitempty"`
	ExternUID string `json:"extern_uid,omitempty"`
	Username  string `json:"username,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
	Name      string `json:"name,omitempty"`
}

type MergeObjectAttributes struct {
	State           string          `json:"state,omitempty"`
	BizID           string          `json:"biz_id,omitempty"`
	TargetProjectID int             `json:"target_project_id,omitempty"`
	WorkInProgress  bool            `json:"work_in_progress,omitempty"`
	Source          MergeProject    `json:"source,omitempty"`
	SourceProjectID int             `json:"source_project_id,omitempty"`
	Title           string          `json:"title,omitempty"`
	URL             string          `json:"url,omitempty"`
	SourceBranch    string          `json:"source_branch,omitempty"`
	UpdatedAt       time.Time       `json:"updated_at,omitempty"`
	ProjectID       int             `json:"project_id,omitempty"`
	AuthorAliyunPk  string          `json:"author_aliyun_pk,omitempty"`
	Action          string          `json:"action,omitempty"`
	TargetCommitID  string          `json:"target_commit_id,omitempty"`
	IsUpdateByPush  bool            `json:"is_update_by_push,omitempty"`
	LastCommit      MergeLastCommit `json:"last_commit,omitempty"`
	LocalID         int             `json:"local_id,omitempty"`
	CreatedAt       time.Time       `json:"created_at,omitempty"`
	Description     string          `json:"description,omitempty"`
	SourceType      string          `json:"source_type,omitempty"`
	MergeStatus     string          `json:"merge_status,omitempty"`
	AuthorID        int             `json:"author_id,omitempty"`
	TargetBranch    string          `json:"target_branch,omitempty"`
	Target          MergeProject    `json:"target,omitempty"`
}

type MergeProject struct {
	SSHURL          string `json:"ssh_url,omitempty"`
	VisibilityLevel int    `json:"visibility_level,omitempty"`
	HTTPURL         string `json:"http_url,omitempty"`
	WebURL          string `json:"web_url,omitempty"`
	Name            string `json:"name,omitempty"`
	Namespace       string `json:"namespace,omitempty"`
}

type MergeLastCommit struct {
	Author    MergeCommitAuthor `json:"author,omitempty"`
	ID        string            `json:"id,omitempty"`
	Message   string            `json:"message,omitempty"`
	URL       string            `json:"url,omitempty"`
	Timestamp time.Time         `json:"timestamp,omitempty"`
}

type MergeCommitAuthor struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

type MergeRepository struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	GitHTTPURL  string `json:"git_http_url,omitempty"`
	GitSSHURL   string `json:"git_ssh_url,omitempty"`
	URL         string `json:"url,omitempty"`
	Homepage    string `json:"homepage,omitempty"`
}
