package main

import (
	"fmt"
	"log"
	"os"

	"mdns-tool/cmd"

	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "mdns-tool",
		Short: "mDNS 网络发现工具",
		Long:  `一个用于 mDNS 服务发现、注册和网络探测的工具`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("欢迎使用 mDNS 工具!")
			fmt.Println("使用 --help 查看可用命令")
			fmt.Println("例如： mdns-tool --help")
		},
	}

	// 全局标志
	var verbose bool
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "详细输出")

	// 注册子命令
	rootCmd.AddCommand(cmd.RegisterCmd)
	rootCmd.AddCommand(cmd.BrowserCmd)

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}
