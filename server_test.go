package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func setupRoot(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hi there"), 0644)
	os.Mkdir(filepath.Join(dir, "sub"), 0755)
	os.WriteFile(filepath.Join(dir, "sub", "a.txt"), []byte("inner"), 0644)
	return dir
}

func TestIndexPage(t *testing.T) {
	dir := setupRoot(t)
	page := indexPage(dir)
	if !strings.Contains(page, "hello.txt") {
		t.Errorf("索引页应包含 hello.txt: %s", page)
	}
	if !strings.Contains(page, "sub/") {
		t.Errorf("索引页应包含子目录 sub/: %s", page)
	}
}

func TestServeFile(t *testing.T) {
	dir := setupRoot(t)
	srv := httptest.NewServer(loggingFileServer(dir))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "hi there" {
		t.Errorf("内容不对: %q", body)
	}
}

func TestServeIndex(t *testing.T) {
	dir := setupRoot(t)
	srv := httptest.NewServer(loggingFileServer(dir))
	defer srv.Close()
	resp, _ := http.Get(srv.URL + "/")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "文件列表") {
		t.Errorf("根路径应返回索引页: %s", body)
	}
}

func TestPathTraversalBlocked(t *testing.T) {
	dir := setupRoot(t)
	srv := httptest.NewServer(loggingFileServer(dir))
	defer srv.Close()
	resp, _ := http.Get(srv.URL + "/../../etc/passwd")
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("目录穿越应被拦截, 得到状态码 %d", resp.StatusCode)
	}
}

func TestStatsEndpoint(t *testing.T) {
	dir := setupRoot(t)
	mux := http.NewServeMux()
	mux.Handle("/", loggingFileServer(dir))
	mux.HandleFunc("/__stats", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, fmt.Sprintf("requests: %d", atomic.LoadInt64(&requestCount)))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	// 先打一个请求累计计数
	http.Get(srv.URL + "/hello.txt")
	resp, _ := http.Get(srv.URL + "/__stats")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "requests:") {
		t.Errorf("应包含 requests 统计, 得到 %s", body)
	}
}
