package cmd

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/grandcat/zeroconf"
	"github.com/spf13/cobra"
)

var BrowserCmd = &cobra.Command{
	Use:   "browser <service_type> <domain>",
	Short: "浏览网络中的 mDNS 服务",
	Long:  `持续搜索网络中的 mDNS 服务，实时输出发现的服务信息，Ctrl+C 退出。`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		serviceType := args[0]
		domain := args[1]
		log.Printf("正在浏览服务类型: %s, 域: %s\n", serviceType, domain)

		resolver, err := zeroconf.NewResolver(nil)
		if err != nil {
			log.Printf("创建 resolver 失败: %v\n", err)
			return
		}

		entries := make(chan *zeroconf.ServiceEntry)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// 监听 Ctrl+C
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		go func() {
			<-sig
			log.Println("停止浏览，程序退出。")
			cancel()
		}()

		// 打印服务
		go func() {
			for entry := range entries {
				log.Printf("发现服务: %s\n", entry.Instance)
				for _, ip := range entry.AddrIPv4 {
					log.Printf("  IP: %s\n", ip.String())
				}
				log.Printf("  端口: %d\n", entry.Port)
				if len(entry.Text) > 0 {
					log.Printf("  TXT: %v\n", entry.Text)
				}
				log.Println("------------------------")
			}
		}()

		err = resolver.Browse(ctx, serviceType, domain, entries)
		if err != nil {
			log.Printf("浏览服务失败: %v\n", err)
			return
		}

		<-ctx.Done()
	},
}
