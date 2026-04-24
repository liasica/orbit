// Copyright (C) orbit. 2025-present.
//
// Created at 2025-11-09, by liasica

package entity

type Member struct {
	RoleID     string `json:"roleId,omitempty"`
	RoleName   string `json:"roleName,omitempty"`
	UserAvatar string `json:"userAvatar,omitempty"`
	UserID     string `json:"userId,omitempty"`
	UserName   string `json:"userName,omitempty"`
}
