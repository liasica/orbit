// Copyright (C) orbit. 2025-present.
//
// Created at 2025-11-03, by liasica

package script

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/liasica/orbit/app"
	"github.com/liasica/orbit/app/cron"
)

func NewServer() *cli.Command {
	return &cli.Command{
		Name:     "server",
		Usage:    "服务端相关指令",
		Category: "服务端指令",
		Commands: []*cli.Command{
			{
				Name:  "run",
				Usage: "运行服务端",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "address",
						Value: "0.0.0.0:80",
						Usage: "服务端监听地址, 例如: 0.0.0.0:80",
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					go cron.Run()
					app.Run(cmd.String("address"))
					return nil
				},
			},
		},
	}
}
