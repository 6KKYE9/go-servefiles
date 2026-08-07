package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	addr := flag.String("addr", ":8080", "监听地址")
	root := flag.String("root", ".", "要提供的目录")
	flag.Parse()

	if _, err := os.Stat(*root); err != nil {
		fmt.Fprintf(os.Stderr, "目录不存在: %s\n", *root)
		os.Exit(1)
	}

	if err := startServer(*root, *addr); err != nil {
		fmt.Fprintln(os.Stderr, "服务器启动失败:", err)
		os.Exit(1)
	}
}
