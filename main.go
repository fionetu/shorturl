package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// ShortenRequest 生成短链请求
type ShortenRequest struct {
	URL string `json:"url"`
}

// ShortenResponse 生成短链响应
type ShortenResponse struct {
	ShortURL string `json:"short_url"`
}

// 内存存储：短码 -> 原始链接
var urlMap = make(map[string]string)

func main() {
	http.HandleFunc("/api/shorten", shortenHandler)
	http.HandleFunc("/", redirectHandler)

	fmt.Println("服务器启动成功，访问：http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

// shortenHandler 生成短链接
func shortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "只支持 POST 请求", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON 解析失败", http.StatusBadRequest)
		return
	}

	shortCode := fmt.Sprintf("code%d", len(urlMap)+1)
	urlMap[shortCode] = req.URL

	resp := ShortenResponse{
		ShortURL: "http://localhost:8080/" + shortCode,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// redirectHandler 短链跳转
func redirectHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[1:]
	if shortCode == "" {
		http.Error(w, "短码不能为空", http.StatusNotFound)
		return
	}

	originalURL, exists := urlMap[shortCode]
	if !exists {
		http.Error(w, "短链接不存在", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}