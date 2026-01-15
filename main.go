package main

import (
    "encoding/json"
    "fmt"
    "log"
    "math/rand"
    "net/http"
    "strings"
    "sync"
    "time"
	"os"
)

// 全局映射：短码 -> 长链接
var urlMap = make(map[string]string)
var mu sync.RWMutex // 保证并发安全

// 生成6位随机短码（仅字母+数字）
func generateShortCode() string {
    const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
    rand.Seed(time.Now().UnixNano())
    b := make([]byte, 6)
    for i := range b {
        b[i] = charset[rand.Intn(len(charset))]
    }
    return string(b)
}

// 请求体结构
type CreateRequest struct {
    URL string `json:"url"`
}

// 响应结构
type CreateResponse struct {
    ShortURL string `json:"short_url"`
}

func main() {
    // 路由
    http.HandleFunc("/create", createHandler)
    http.HandleFunc("/", redirectHandler)

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    fmt.Printf("服务启动在端口 %s\n", port)
    log.Fatal(http.ListenAndServe(":"+port, nil)) 
}

// POST /create 创建短链接
func createHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "只支持 POST 请求", http.StatusMethodNotAllowed)
        return
    }

    // 解析 JSON
    var req CreateRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "无效的 JSON 格式", http.StatusBadRequest)
        return
    }

    // 简单校验 URL
    if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
        http.Error(w, "URL 必须以 http:// 或 https:// 开头", http.StatusBadRequest)
        return
    }

    // 生成唯一短码（简单重试机制）
    shortCode := ""
    mu.Lock()
    for {
        shortCode = generateShortCode()
        if _, exists := urlMap[shortCode]; !exists {
            urlMap[shortCode] = req.URL
            break
        }
        // 极小概率冲突，重试
    }
    mu.Unlock()

    // 返回结果
    resp := CreateResponse{ShortURL: "http://localhost:8080/" + shortCode}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

// GET /{shortCode} 重定向
func redirectHandler(w http.ResponseWriter, r *http.Request) {
    // 获取路径（去掉前导 /）
    shortCode := strings.TrimPrefix(r.URL.Path, "/")

    // 根路径直接返回说明
    if shortCode == "" {
        w.Write([]byte("欢迎使用短链接服务！请 POST 到 /create"))
        return
    }

    // 查找长链接
    mu.RLock()
    longURL, exists := urlMap[shortCode]
    mu.RUnlock()

    if !exists {
        http.Error(w, "短链接不存在", http.StatusNotFound)
        return
    }

    // 302 临时重定向
    http.Redirect(w, r, longURL, http.StatusFound)
}