package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"mdns-tool/config"

	"github.com/grandcat/zeroconf"
	"github.com/spf13/cobra"
)

var configPath string

var RegisterCmd = &cobra.Command{
	Use:   "register",
	Short: "注册 mDNS 服务（进程常驻，Ctrl+C 注销）",
	Long:  `读取 config.yaml 注册单个 mDNS 服务，进程常驻，Ctrl+C 自动注销。`,
	Run: func(cmd *cobra.Command, args []string) {
		if configPath == "" {
			configPath = "config.yaml"
		}
		fmt.Printf("使用配置文件: %s\n", configPath)

		// 读取单个服务配置
		var svc config.Service
		cfg, err := config.ReadConfig(configPath)
		if err == nil && len(cfg.Services) > 0 {
			svc = cfg.Services[0]
		} else {
			// 兼容单服务配置（无 services 字段）
			data, err := os.ReadFile(configPath)
			if err != nil {
				fmt.Printf("读取配置失败: %v\n", err)
				return
			}
			if err := config.UnmarshalSingleService(data, &svc); err != nil {
				fmt.Printf("解析配置失败: %v\n", err)
				return
			}
		}

		fmt.Printf("注册服务: %s 类型: %s 端口: %d 域: %s\n", svc.Name, svc.Type, svc.Port, svc.Domain)
		server, err := zeroconf.Register(svc.Name, svc.Type, svc.Domain, svc.Port, svc.Txt, nil)
		if err != nil {
			fmt.Printf("注册服务失败: %v\n", err)
			return
		}
		fmt.Println("服务已注册，按 Ctrl+C 注销并退出...")

		// 监听 Ctrl+C
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		fmt.Println("注销服务...")
		server.Shutdown()
		fmt.Println("服务已注销，程序退出。")
	},
}

func init() {
	RegisterCmd.Flags().StringVarP(&configPath, "config", "c", "config.yaml", "指定配置文件路径")
}
