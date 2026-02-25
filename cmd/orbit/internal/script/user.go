// Copyright (C) orbit. 2025-present.
//
// Created at 2025-11-09, by liasica

package script

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/liasica/orbit/app/service"
)

func NewUser() *cli.Command {
	return &cli.Command{
		Name:     "user",
		Usage:    "用户相关指令",
		Category: "用户指令",
		Commands: []*cli.Command{
			{
				Name:  "sync",
				Usage: "同步用户数据库",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					service.NewUser().Sync()
					return nil
				},
			},
		},
	}
}
