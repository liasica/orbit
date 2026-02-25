// Copyright (C) orbit. 2025-present.
//
// Created at 2025-11-09, by liasica

package script

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v3"

	"github.com/liasica/orbit/app/service"
	"github.com/liasica/orbit/config/yc"
	"github.com/liasica/orbit/integration/yunxiao"
)

func NewYunxiao() *cli.Command {
	return &cli.Command{
		Name:     "yunxiao",
		Usage:    "云效相关指令",
		Category: "云效指令",
		Commands: []*cli.Command{
			{
				Name:  "configure",
				Usage: "更新配置",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					now := time.Now()
					log.Info().Msg("开始更新云效配置...")

					data, err := yunxiao.GetConfigure()
					if err != nil {
						log.Fatal().Err(err)
					}

					err = yc.Store(data)
					if err != nil {
						log.Fatal().Err(err)
					}

					log.Info().Msg("云效配置更新完成，耗时: " + time.Since(now).String())
					return nil
				},
			},
			{
				Name:  "field",
				Usage: "云效更新字段配置",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					service.NewGitlab().StoreProjects()
					service.NewYunxiao().UpdateRepositoryField()
					return nil
				},
			},
		},
	}
}
