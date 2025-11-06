package cmd

import (
	"context"
	"fmt"
	"log"

	// "os"
	// "os/signal"
	// "syscall"
	"time"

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
		fmt.Printf("正在浏览服务类型: %s, 域: %s\n", serviceType, domain)
		resolver, err := zeroconf.NewResolver(nil)
		if err != nil {
			log.Fatalln("Failed to initialize resolver:", err.Error())
		}

		entries := make(chan *zeroconf.ServiceEntry)
		go func(results <-chan *zeroconf.ServiceEntry) {
			for entry := range results {
				log.Println(entry)
			}
			log.Println("No more entries.")
		}(entries)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
		defer cancel()
		err = resolver.Browse(ctx, "_workstation._tcp", "local.", entries)
		if err != nil {
			log.Fatalln("Failed to browse:", err.Error())
		}

		<-ctx.Done()

		// resolver, err := zeroconf.NewResolver(nil)
		// if err != nil {
		// 	fmt.Printf("创建 resolver 失败: %v\n", err)
		// 	return
		// }

		// entries := make(chan *zeroconf.ServiceEntry)

		// // 监听 Ctrl+C
		// ctx, cancel := context.WithCancel(context.Background())
		// sig := make(chan os.Signal, 1)
		// signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		// go func() {
		// 	<-sig
		// 	fmt.Println("停止浏览，程序退出。")
		// 	cancel()
		// }()

		// go func(results <-chan *zeroconf.ServiceEntry) {
		// 	for entry := range results {
		// 		fmt.Printf("发现服务: %s\n", entry.Instance)
		// 		for _, ip := range entry.AddrIPv4 {
		// 			fmt.Printf("  IP: %s\n", ip.String())
		// 		}
		// 		fmt.Printf("  端口: %d\n", entry.Port)
		// 		if len(entry.Text) > 0 {
		// 			fmt.Printf("  TXT: %v\n", entry.Text)
		// 		}
		// 		fmt.Println("------------------------")
		// 	}
		// }(entries)

		// // 只调用一次 Browse，持续监听 entries 通道
		// err = resolver.Browse(ctx, "_"+serviceType+"._tcp", domain, entries)
		// if err != nil {
		// 	fmt.Printf("浏览服务失败: %v\n", err)
		// 	return
		// }

		// <-ctx.Done()
	},
}
