package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// 一个简单的请求计数器，方便看服务器跑了多少请求。
var requestCount int64

// 带日志的静态文件处理器，顺手统计请求数。
func loggingFileServer(root string) http.Handler {
	fileServer := http.FileServer(http.Dir(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&requestCount, 1)
		start := time.Now()

		// 防目录穿越：把 .. 清掉，避免读到 root 外面
		clean := filepath.Clean(r.URL.Path)
		if strings.Contains(r.URL.Path, "..") {
			http.Error(w, "非法路径", http.StatusBadRequest)
			return
		}
		_ = clean

		// 根路径给个简单索引页，方便直接打开看
		if r.URL.Path == "/" {
			io.WriteString(w, indexPage(root))
			fmt.Printf("[%s] %s %s -> 索引页 (%s)\n", start.Format("15:04:05"), r.Method, r.URL.Path, time.Since(start))
			return
		}

		fileServer.ServeHTTP(w, r)
		fmt.Printf("[%s] %s %s (%s)\n", start.Format("15:04:05"), r.Method, r.URL.Path, time.Since(start))
	})
}

// 列出 root 下的文件和目录，拼成简单 HTML。
func indexPage(root string) string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return "读目录出错: " + err.Error()
	}
	var b strings.Builder
	b.WriteString("<h1>文件列表</h1><ul>")
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		b.WriteString(fmt.Sprintf(`<li><a href="/%s">%s</a></li>`, name, name))
	}
	b.WriteString("</ul>")
	return b.String()
}

func startServer(root string, addr string) error {
	if root == "" {
		root = "."
	}
	mux := http.NewServeMux()
	mux.Handle("/", loggingFileServer(root))
	fmt.Printf("在 %s 提供 %s 下的文件\n", addr, root)
	fmt.Printf("已处理请求数: 用 /__stats 看\n")
	mux.HandleFunc("/__stats", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, fmt.Sprintf("requests: %d", atomic.LoadInt64(&requestCount)))
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	return srv.ListenAndServe()
}
