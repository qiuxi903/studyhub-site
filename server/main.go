package main

import (
	"embed"
	"flag"
	"fmt"
	"html"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed content media
var embedded embed.FS

func main() {
	addr := flag.String("addr", ":18090", "listen address")
	webDir := flag.String("web", "", "frontend dist directory (auto-detect: web/dist, ../web/dist)")
	dataFile := flag.String("data", "", "数据路径（SQLite；传旧版 store.json 路径会自动迁移为同目录 store.db）")
	makeAdmin := flag.String("make-admin", "", "把指定用户提升为管理员后退出，例如：-make-admin 用户名")
	setPassword := flag.String("set-password", "", "重置指定用户的密码后退出，例如：-set-password 用户名:新密码")
	flag.Parse()

	base, err := loadBase(embedded)
	if err != nil {
		log.Fatalf("load content: %v", err)
	}
	resolvedWeb := resolveWebDir(*webDir)
	resolvedData := resolveDataFile(*dataFile)
	store, err := openStore(resolvedData, base)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}

	// 命令行管理工具（配合 docker exec / systemd 环境使用）
	if *makeAdmin != "" {
		u := store.FindUserByUsername(*makeAdmin)
		if u == nil {
			log.Fatalf("用户 %q 不存在", *makeAdmin)
		}
		if err := store.SetRole(u.ID, RoleAdmin); err != nil {
			log.Fatalf("提升管理员失败: %v", err)
		}
		fmt.Printf("已将 %s（%s）提升为管理员\n", u.Nickname, u.Username)
		return
	}
	if *setPassword != "" {
		name, pw, ok := strings.Cut(*setPassword, ":")
		u := store.FindUserByUsername(name)
		if !ok || u == nil {
			log.Fatalf("用法：-set-password 用户名:新密码（用户 %q 需已存在）", name)
		}
		if len([]rune(pw)) < 6 {
			log.Fatalf("新密码至少 6 位")
		}
		if err := store.SetPassword(u.ID, pw); err != nil {
			log.Fatalf("重置密码失败: %v", err)
		}
		fmt.Printf("已重置 %s 的密码，并下线其全部设备\n", u.Username)
		return
	}

	bili := newBiliService()
	s := &Server{
		base: base, store: store, bili: bili, started: time.Now(),
		limiter: newRateLimiter(), lastComment: map[string]time.Time{}, reportCount: map[string]int{},
	}
	s.rebuildContent()
	*webDir = resolvedWeb
	*dataFile = store.DBDialect()
	if st, err := os.Stat(filepath.Join(resolvedWeb, "downloads", "studyhub-app.apk")); err == nil {
		kb := float64(st.Size()) / 1024
		if kb >= 1024 {
			s.appSize = fmt.Sprintf("%.2f MB", kb/1024)
		} else {
			s.appSize = fmt.Sprintf("%.1f KB", kb)
		}
	}

	api := http.NewServeMux()
	s.routes(api)

	root := http.NewServeMux()
	root.Handle("/api/", s.cors(s.withLogging(s.maintenance(api))))

	mediaFS, err := fs.Sub(embedded, "media")
	if err != nil {
		log.Fatalf("media fs: %v", err)
	}
	mediaHandler := http.StripPrefix("/media/", http.FileServer(http.FS(mediaFS)))
	root.Handle("/media/", s.cors(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Header().Set("Accept-Ranges", "bytes")
		mediaHandler.ServeHTTP(w, r)
	})))
	root.HandleFunc("/poster/", s.handlePoster)

	distFS := os.DirFS(*webDir)
	fileServer := http.FileServer(http.FS(distFS))
	root.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if p != "index.html" && !strings.HasPrefix(p, "assets/") && containsDot(p) {
			if f, err := distFS.Open(p); err == nil {
				st, err := f.Stat()
				f.Close()
				if err == nil && st != nil && !st.IsDir() {
					if strings.HasSuffix(strings.ToLower(p), ".apk") {
						w.Header().Set("Content-Type", "application/vnd.android.package-archive")
						w.Header().Set("Content-Disposition", "attachment; filename=\"studyhub-app.apk\"")
					}
					fileServer.ServeHTTP(w, r)
					return
				}
			}
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(p, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			if f, err := distFS.Open(p); err == nil {
				f.Close()
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		index, err := os.ReadFile(filepath.Join(*webDir, "index.html"))
		if err != nil {
			http.Error(w, "frontend not built: run `npm run build` in web/ first", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(index)
	})

	srv := &http.Server{
		Addr:              *addr,
		Handler:           root,
		ReadHeaderTimeout: 10 * time.Second,
	}
	c := s.ct()
	log.Printf("%s server listening on %s (web=%s, data=%s, users=%d, topics=%d)", c.Site.Name, *addr, *webDir, *dataFile, store.Counts()["users"], len(c.Topics))
	if !store.HasAdmin() {
		log.Printf("notice: 站点暂无管理员，下一位注册的用户将自动成为管理员（也可用 -make-admin 用户名 指定）")
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func containsDot(p string) bool {
	return strings.Contains(filepath.Base(p), ".")
}

// resolveWebDir 让同一个可执行文件无论从项目根目录还是 server/ 目录启动都能找到前端产物。
func resolveWebDir(explicit string) string {
	if explicit != "" {
		return explicit
	}
	candidates := []string{"web/dist", "../web/dist"}
	for _, c := range candidates {
		if st, err := os.Stat(filepath.Join(c, "index.html")); err == nil && !st.IsDir() {
			return c
		}
	}
	return "web/dist"
}

// resolveDataFile 优先复用已有数据文件，找不到时落到与工作目录匹配的默认位置。
func resolveDataFile(explicit string) string {
	if explicit != "" {
		return explicit
	}
	candidates := []string{"server/data/store.json", "data/store.json"}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	if st, err := os.Stat("server"); err == nil && st.IsDir() {
		return "server/data/store.json"
	}
	return "data/store.json"
}

// cors 允许本地开发（Vite 5173）跨端口携带 Cookie 调用 API。
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, PUT, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		// 不刷屏：视频流与封面的每次 Range 请求不打日志
		if strings.HasPrefix(r.URL.Path, "/api/stream/") || strings.HasPrefix(r.URL.Path, "/api/bili/") || r.URL.Path == "/api/health" {
			return
		}
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.RequestURI(), rec.status, time.Since(start).Round(time.Millisecond))
	})
}

func xmlEscape(s string) string {
	return html.EscapeString(s)
}

// handlePoster 动态生成各学科的视频封面（SVG，1280x720）。
func (s *Server) handlePoster(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/poster/")
	id := strings.TrimSuffix(name, ".svg")
	sub, ok := s.ct().SubjectByID[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	bg := "#1f2937"
	if len(sub.Color) >= 2 {
		bg = sub.Color[1]
	} else if len(sub.Color) == 1 {
		bg = sub.Color[0]
	}
	var rows strings.Builder
	rows.WriteString(fmt.Sprintf(
		`<text x="96" y="326" font-family="'PingFang SC','Microsoft YaHei',sans-serif" font-size="96" font-weight="900" fill="#ffffff">%s</text>`,
		xmlEscape(sub.Name)))
	rows.WriteString(fmt.Sprintf(
		`<text x="98" y="392" font-family="'PingFang SC','Microsoft YaHei',sans-serif" font-size="36" font-weight="600" fill="#ffffff" fill-opacity="0.86">%s</text>`,
		xmlEscape("精讲视频 · 知识点讲解")))
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1280" height="720" viewBox="0 0 1280 720">
  <rect width="1280" height="720" fill="%s"/>
  <circle cx="1040" cy="140" r="230" fill="#ffffff" fill-opacity="0.10"/>
  <circle cx="1170" cy="560" r="170" fill="#000000" fill-opacity="0.10"/>
  <circle cx="930" cy="380" r="120" fill="none" stroke="#ffffff" stroke-opacity="0.16" stroke-width="14"/>
  %s
</svg>`, bg, rows.String())
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(svg))
}
