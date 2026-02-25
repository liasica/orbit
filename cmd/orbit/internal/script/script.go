// Copyright (C) orbit. 2025-present.
//
// Created at 2025-11-03, by liasica

package script

import (
	"context"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/liasica/orbit/boot"
	"github.com/liasica/orbit/config"
)

// 定义全局 flags
var globalFlags = []cli.Flag{
	&cli.StringFlag{
		Name:    "config",
		Aliases: []string{"c"},
		Value:   "./configs/config.yaml",
		Usage:   "配置文件路径, 例如: ./configs/config.yaml",
	},
}

// initConfigHook 初始化配置的 Before 钩子
var initConfigHook = func(ctx context.Context, c *cli.Command) (context.Context, error) {
	// 全局参数：在任何子命令执行前初始化配置
	cfgPath := c.String("config")
	boot.Bootstrap(cfgPath)
	return ctx, nil
}

// addGlobalFlags 为命令添加全局 flags 和配置初始化钩子
func addGlobalFlags(cmd *cli.Command) *cli.Command {
	cmd.Flags = append(globalFlags, cmd.Flags...)
	// 为子命令添加 Before 钩子以初始化配置
	if cmd.Before == nil {
		cmd.Before = initConfigHook
	}
	return cmd
}

func Run() {
	cmd := &cli.Command{
		Name:                   "orbit",
		Usage:                  "极光出行协作工具",
		Version:                config.GetVersion(),
		Flags:                  globalFlags,
		UseShortOptionHandling: true,
		Before:                 initConfigHook,
		Commands: []*cli.Command{
			// 服务端指令
			addGlobalFlags(NewServer()),
			// 云效指令
			addGlobalFlags(NewYunxiao()),
			// 用户指令
			addGlobalFlags(NewUser()),
		},
	}

	_ = cmd.Run(context.Background(), os.Args)
}
