package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

const (
	cookieName      = "sh_session"
	webCookieMaxAge = 30 * 24 * 3600 // 网页版 Cookie 保留 30 天，服务端每次访问滑动续签
	appCookieMaxAge = 10 * 365 * 24 * 3600
)

type Server struct {
	content atomic.Pointer[Content]
	base    *Content
	store   *Store
	bili    *BiliService
	appSize string
	started time.Time
	limiter *rateLimiter

	talkMu      sync.Mutex
	lastComment map[string]time.Time // 发言冷却：每个用户上次发言时间
	reportCount map[string]int       // 举报限流：每个用户每小时次数
	reportReset time.Time
}

// ct 返回当前生效内容（后台修改后整体替换指针，读侧无锁）。
func (s *Server) ct() *Content {
	return s.content.Load()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{"error": msg, "code": code})
}

// requestTokens 返回请求里携带的全部会话凭据：Authorization: Bearer 优先，其次是 Cookie。
func requestTokens(r *http.Request) []string {
	var out []string
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		if tok := strings.TrimSpace(strings.TrimPrefix(h, "Bearer ")); tok != "" {
			out = append(out, tok)
		}
	}
	if c, err := r.Cookie(cookieName); err == nil && c.Value != "" {
		if len(out) == 0 || out[0] != c.Value {
			out = append(out, c.Value)
		}
	}
	return out
}

// authUser 依次尝试请求里的凭据：本机残留的失效 token 不应遮蔽仍然有效的 Cookie 会话。
// staleToken 为 true 表示 Bearer token 无效、但后面的 Cookie 会话有效（前端据此清掉旧 token）。
func (s *Server) authUser(r *http.Request) (user *PublicUser, tok, kind string, renewed, staleToken bool) {
	for i, t := range requestTokens(r) {
		u, k, rn := s.store.Auth(t, clientIP(r), shortUA(r.UserAgent()), isAppRequest(r))
		if u == nil {
			continue
		}
		return u, t, k, rn, i > 0
	}
	return nil, "", "", false, false
}

// authToken 返回实际认证成功的凭据（未登录返回空串）。
func (s *Server) authToken(r *http.Request) string {
	if user, tok, _, _, _ := s.authUser(r); user != nil {
		return tok
	}
	return ""
}

// isAppRequest 判断请求是否来自 Android 客户端（WebView UA 带 StudyHubApp）。
func isAppRequest(r *http.Request) bool {
	return strings.Contains(r.Header.Get("User-Agent"), "StudyHubApp")
}

func clientIP(r *http.Request) string {
	if v := strings.TrimSpace(strings.Split(r.Header.Get("X-Real-Ip"), ",")[0]); v != "" {
		return v
	}
	if v := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0]); v != "" {
		return v
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

var uaMobileRe = regexp.MustCompile(`(?i)(android|iphone|ipad|mobile)`)

// shortUA 把 UA 精简成可读的设备描述，用于后台「最近登录设备」。
func shortUA(ua string) string {
	switch {
	case strings.Contains(ua, "StudyHubApp"):
		if i := strings.Index(ua, "StudyHubApp/"); i >= 0 {
			rest := ua[i+len("StudyHubApp/"):]
			if j := strings.IndexAny(rest, " "); j >= 0 {
				rest = rest[:j]
			}
			return "非正常学习 APP v" + rest
		}
		return "非正常学习 APP"
	case strings.Contains(ua, "MicroMessenger"):
		return "微信内置浏览器"
	case strings.Contains(ua, "HarmonyOS"):
		return "HarmonyOS 浏览器"
	case strings.Contains(ua, "iPhone"):
		return "iPhone 浏览器"
	case strings.Contains(ua, "Android"):
		return "安卓浏览器"
	case strings.Contains(ua, "Windows"):
		return "Windows 浏览器"
	case strings.Contains(ua, "Macintosh"), strings.Contains(ua, "Mac OS"):
		return "Mac 浏览器"
	case strings.Contains(ua, "Linux"):
		return "Linux 浏览器"
	case strings.Contains(ua, "curl"):
		return "curl"
	}
	return "未知设备"
}

// currentUser 解析当前登录用户，并在会话续签 / 升级时重新下发 Cookie。
func (s *Server) currentUser(w http.ResponseWriter, r *http.Request) *PublicUser {
	user, tok, kind, renewed, _ := s.authUser(r)
	if user == nil {
		return nil
	}
	if renewed {
		http.SetCookie(w, sessionCookie(tok, kind))
	}
	return user
}

func (s *Server) requireUser(w http.ResponseWriter, r *http.Request) *PublicUser {
	user := s.currentUser(w, r)
	if user == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized", "请先登录")
		return nil
	}
	return user
}

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) *PublicUser {
	user := s.currentUser(w, r)
	if user == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized", "请先登录")
		return nil
	}
	if user.Role != RoleAdmin {
		writeErr(w, http.StatusForbidden, "forbidden", "需要管理员权限")
		return nil
	}
	return user
}

func sessionCookie(token, kind string) *http.Cookie {
	maxAge := webCookieMaxAge
	if kind == "app" {
		maxAge = appCookieMaxAge
	}
	return &http.Cookie{
		Name: cookieName, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func decodeBody(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	return dec.Decode(v)
}

func pageArgs(r *http.Request, def, max int) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size < 1 {
		size = def
	}
	if size > max {
		size = max
	}
	return page, size
}

// ---- 简易限流（登录 / 注册 / 反馈） ----

// limiterKey 返回限流用的键。能拿到真实客户端 IP（经过反代带了转发头，或来自公网地址）时按 IP 限流；
// 否则（本机 / 内网 / Docker 网桥，所有访客共用同一个来源地址）用共享桶并放宽上限，避免误伤正常用户。
func (s *Server) limiterKey(r *http.Request, name string) (string, bool) {
	ip := clientIP(r)
	proxied := r.Header.Get("X-Real-Ip") != "" || r.Header.Get("X-Forwarded-For") != ""
	if p := net.ParseIP(ip); !proxied && (ip == "" || p == nil || p.IsLoopback() || p.IsPrivate() || p.IsLinkLocalUnicast() || p.IsUnspecified()) {
		return name + ":shared", true
	}
	return name + ":" + ip, false
}

func loginFailLimit(shared bool) int {
	if shared {
		return 60
	}
	return 15
}

// limit 计数并判断是否放行：window 内每个来源最多 perIP 次（共享来源为 sharedLimit 次）。
func (s *Server) limit(r *http.Request, name string, perIP, sharedLimit int, window time.Duration) bool {
	key, shared := s.limiterKey(r, name)
	max := perIP
	if shared {
		max = sharedLimit
	}
	return s.limiter.hit(key, max, window)
}

// limitCount 只查询当前窗口内已命中的次数（不计数）。
func (s *Server) limitCount(r *http.Request, name string) (int, bool) {
	key, shared := s.limiterKey(r, name)
	return s.limiter.count(key), shared
}

type rateBucket struct {
	n     int
	reset time.Time
}

type rateLimiter struct {
	mu sync.Mutex
	m  map[string]*rateBucket
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{m: map[string]*rateBucket{}}
}

// count 返回当前窗口内已命中的次数（不计数）。
func (l *rateLimiter) count(key string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if b := l.m[key]; b != nil && time.Now().Before(b.reset) {
		return b.n
	}
	return 0
}

// hit 计数并判断是否放行：window 内最多 limit 次。
func (l *rateLimiter) hit(key string, limit int, window time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	b := l.m[key]
	if b == nil || now.After(b.reset) {
		b = &rateBucket{reset: now.Add(window)}
		l.m[key] = b
	}
	b.n++
	// 顺带清理过期桶，避免长期运行后膨胀
	if len(l.m) > 5000 {
		for k, x := range l.m {
			if now.After(x.reset) {
				delete(l.m, k)
			}
		}
	}
	return b.n <= limit
}

// ---- 视图结构 ----

type subjectView struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Icon   string   `json:"icon"`
	Color  []string `json:"color"`
	Intro  string   `json:"intro"`
	Topics []Topic  `json:"topics"`
	Extra  []Topic  `json:"extra"`
}

type libraryView struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Subject     string `json:"subject"`
	SubjectName string `json:"subjectName"`
	Desc        string `json:"desc"`
	VIP         bool   `json:"vip"`
	Downloads   int    `json:"downloads"`
	Locked      bool   `json:"locked"`
}

func (s *Server) topicView(t *Topic) Topic {
	cp := *t
	cp.Views = t.Views + s.store.Views(t.ID)
	return cp
}

func (s *Server) subjectView(c *Content, sub *Subject) subjectView {
	v := subjectView{
		ID: sub.ID, Name: sub.Name, Icon: sub.Icon,
		Color: sub.Color, Intro: sub.Intro,
		Topics: []Topic{}, Extra: []Topic{},
	}
	for _, id := range sub.Topics {
		if t, ok := c.TopicByID[id]; ok && !t.Hidden {
			v.Topics = append(v.Topics, s.topicView(t))
		}
	}
	for _, id := range sub.Extra {
		if t, ok := c.TopicByID[id]; ok && !t.Hidden {
			v.Extra = append(v.Extra, s.topicView(t))
		}
	}
	return v
}

func (s *Server) gradeCount(c *Content, gid string) int {
	n := 0
	for _, t := range c.visibleTopics() {
		if containsString(t.Grades, gid) {
			n++
		}
	}
	return n
}

func (s *Server) libraryView(c *Content, d *LibraryDoc, user *PublicUser) libraryView {
	v := libraryView{
		ID: d.ID, Title: d.Title, Subject: d.Subject, Desc: d.Desc, VIP: d.VIP,
		Downloads: s.store.DownloadCount(d.ID),
	}
	if sub, ok := c.SubjectByID[d.Subject]; ok {
		v.SubjectName = sub.Name
	}
	v.Locked = d.VIP && !(user != nil && user.VIPActive)
	return v
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n]) + "…"
}

// ---- 路由 ----

func (s *Server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stream/bili/{bvid}", s.handleBiliStream)
	mux.HandleFunc("GET /api/bili/cover/{bvid}", s.handleBiliCover)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "time": time.Now()})
	})
	mux.HandleFunc("GET /api/site", s.handleSite)
	mux.HandleFunc("GET /api/home", s.handleHome)
	mux.HandleFunc("GET /api/recommend", s.handleRecommend)
	mux.HandleFunc("GET /api/subjects", s.handleSubjects)
	mux.HandleFunc("GET /api/subjects/{id}", s.handleSubject)
	mux.HandleFunc("GET /api/topics", s.handleTopics)
	mux.HandleFunc("GET /api/topics/{id}", s.handleTopic)
	mux.HandleFunc("GET /api/search", s.handleSearch)
	mux.HandleFunc("GET /api/grades", s.handleGrades)
	mux.HandleFunc("GET /api/grades/{id}", s.handleGrade)
	mux.HandleFunc("GET /api/quizzes", s.handleQuizzes)
	mux.HandleFunc("POST /api/quizzes/grade", s.handleQuizGrade)
	mux.HandleFunc("GET /api/formulas", s.handleFormulas)
	mux.HandleFunc("GET /api/library", s.handleLibrary)
	mux.HandleFunc("GET /api/library/{id}", s.handleLibraryDoc)
	mux.HandleFunc("GET /api/library/{id}/download", s.handleLibraryDownload)

	mux.HandleFunc("POST /api/auth/register", s.handleRegister)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/auth/me", s.handleMe)
	mux.HandleFunc("POST /api/me/vip/free", s.handleFreeVIP)
	mux.HandleFunc("PUT /api/me/profile", s.handleUpdateProfile)
	mux.HandleFunc("POST /api/me/password", s.handleChangePassword)
	mux.HandleFunc("POST /api/me/onboarding", s.handleOnboarding)
	mux.HandleFunc("GET /api/me/settings", s.handleGetSettings)
	mux.HandleFunc("PUT /api/me/settings", s.handleSaveSettings)
	mux.HandleFunc("GET /api/me/export", s.handleExport)
	mux.HandleFunc("DELETE /api/me/account", s.handleDeleteAccount)
	mux.HandleFunc("GET /api/me/overview", s.handleOverview)
	mux.HandleFunc("GET /api/me/stats", s.handleMyStats)
	mux.HandleFunc("GET /api/me/favorites", s.handleFavorites)
	mux.HandleFunc("POST /api/me/favorites/merge", s.handleMergeFavorites)
	mux.HandleFunc("POST /api/me/favorites/remove", s.handleRemoveFavorites)
	mux.HandleFunc("POST /api/favorites/{topicId}", s.handleAddFavorite)
	mux.HandleFunc("DELETE /api/favorites/{topicId}", s.handleRemoveFavorite)
	mux.HandleFunc("PUT /api/favorites/{topicId}", s.handleUpdateFavorite)
	mux.HandleFunc("GET /api/me/history", s.handleHistory)
	mux.HandleFunc("DELETE /api/me/history", s.handleClearHistory)
	mux.HandleFunc("POST /api/history", s.handleSaveHistory)
	mux.HandleFunc("GET /api/me/quizzes", s.handleMyQuizzes)
	mux.HandleFunc("GET /api/me/comments", s.handleMyComments)
	mux.HandleFunc("GET /api/me/notes", s.handleMyNotes)
	mux.HandleFunc("PUT /api/topics/{id}/note", s.handleSaveNote)
	mux.HandleFunc("PUT /api/topics/{id}/mastery", s.handleSaveMastery)
	mux.HandleFunc("GET /api/me/wrongbook", s.handleWrongBook)
	mux.HandleFunc("POST /api/me/wrongbook", s.handleWrongAdd)
	mux.HandleFunc("POST /api/me/wrongbook/resolve", s.handleWrongResolve)
	mux.HandleFunc("POST /api/me/wrongbook/merge", s.handleWrongMerge)
	mux.HandleFunc("POST /api/me/wrongbook/remove", s.handleWrongRemove)
	mux.HandleFunc("POST /api/me/pomodoro", s.handlePomodoro)
	mux.HandleFunc("GET /api/me/messages", s.handleMessages)
	mux.HandleFunc("GET /api/me/messages/unread", s.handleUnread)
	mux.HandleFunc("POST /api/me/messages/read", s.handleMessagesRead)

	mux.HandleFunc("GET /api/topics/{id}/comments", s.handleComments)
	mux.HandleFunc("POST /api/topics/{id}/comments", s.handleAddComment)
	mux.HandleFunc("GET /api/comments/{id}/replies", s.handleReplies)
	mux.HandleFunc("PUT /api/comments/{id}", s.handleEditComment)
	mux.HandleFunc("DELETE /api/comments/{id}", s.handleDeleteComment)
	mux.HandleFunc("POST /api/comments/{id}/like", s.handleLikeComment)
	mux.HandleFunc("POST /api/comments/{id}/report", s.handleReportComment)

	mux.HandleFunc("POST /api/feedback", s.handleFeedback)
	mux.HandleFunc("POST /api/ads/{id}/impression", s.handleAdImpression)
	mux.HandleFunc("POST /api/ads/{id}/click", s.handleAdClick)
	mux.HandleFunc("GET /api/ads/stats", s.handleAdStats)
	mux.HandleFunc("GET /api/app/info", s.handleAppInfo)

	s.adminRoutes(mux)
}

// maintenance 开启维护模式后，除管理员外所有业务接口返回 503。
func (s *Server) maintenance(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if st := s.store.SettingsSnapshot(); st.Maintenance && strings.HasPrefix(p, "/api/") {
			switch p {
			case "/api/health", "/api/site", "/api/auth/login", "/api/auth/logout", "/api/auth/me":
			default:
				if user, _, _, _, _ := s.authUser(r); user == nil || user.Role != RoleAdmin {
					writeErr(w, http.StatusServiceUnavailable, "maintenance", st.MaintenanceNotice)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// rebuildContent 在后台修改内容或站点设置后重建生效内容。
func (s *Server) rebuildContent() {
	st := s.store.SettingsSnapshot()
	site := s.base.Site
	if st.SiteName != "" {
		site.Name = st.SiteName
	}
	if st.Slogan != "" {
		site.Slogan = st.Slogan
	}
	site.ICP = st.ICP
	site.Countdown = st.Countdown
	s.content.Store(buildContent(s.base, s.store.OverlaySnapshot(), s.bili, site))
}

func (s *Server) audit(w http.ResponseWriter, r *http.Request, admin *PublicUser, action, target, detail string) {
	_ = w
	s.store.audit(admin, action, target, detail, clientIP(r))
}

// handleBiliStream 代理哔哩哔哩视频流给本站播放器（支持 Range，便于拖动进度）。
func (s *Server) handleBiliStream(w http.ResponseWriter, r *http.Request) {
	bvid := r.PathValue("bvid")
	if !bvidPattern.MatchString(bvid) {
		writeErr(w, http.StatusBadRequest, "bad_request", "无效的视频编号")
		return
	}
	if err := s.bili.Serve(w, r, bvid); err != nil {
		log.Printf("bili stream %s: %v", bvid, err)
		writeErr(w, http.StatusBadGateway, "stream_error", "视频源暂时不可用，请稍后重试")
		return
	}
}

func (s *Server) handleBiliCover(w http.ResponseWriter, r *http.Request) {
	bvid := r.PathValue("bvid")
	if !bvidPattern.MatchString(bvid) {
		http.NotFound(w, r)
		return
	}
	if err := s.bili.ServeCover(w, r, bvid); err != nil {
		http.NotFound(w, r)
	}
}

// ---- 站点公开设置 ----

func (s *Server) handleSite(w http.ResponseWriter, r *http.Request) {
	st := s.store.SettingsSnapshot()
	out := st.publicSettings()
	out["user"] = s.currentUser(w, r)
	c := s.ct()
	// 学科列表供注册引导 / 设置页选择「在学、想学」
	subs := make([]map[string]any, 0, len(c.Subjects))
	for _, sub := range c.visibleSubjects() {
		subs = append(subs, map[string]any{"id": sub.ID, "name": sub.Name, "color": sub.Color})
	}
	out["subjects"] = subs
	out["counts"] = s.store.Counts()
	writeJSON(w, http.StatusOK, out)
}

// ---- 内容类接口 ----

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	subs := make([]subjectView, 0, len(c.Subjects))
	for i := range c.Subjects {
		if !c.Subjects[i].Hidden {
			subs = append(subs, s.subjectView(c, &c.Subjects[i]))
		}
	}
	grades := make([]map[string]any, 0, len(gradeDefs))
	for _, g := range gradeDefs {
		grades = append(grades, map[string]any{
			"id": g.ID, "name": g.Name, "desc": g.Desc, "icon": g.Icon, "count": s.gradeCount(c, g.ID),
		})
	}
	topics := c.visibleTopics()
	writeJSON(w, http.StatusOK, map[string]any{
		"site":     c.Site,
		"nav":      c.Nav,
		"subjects": subs,
		"ads":      c.visibleAds(),
		"grades":   grades,
		"user":     s.currentUser(w, r),
		"stats": map[string]int{
			"topics":   len(topics),
			"subjects": len(subs),
			"quizzes":  len(c.Quizzes),
			"library":  len(c.Library),
			"formulas": len(c.Formulas),
		},
	})
}

func (s *Server) handleSubjects(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	out := make([]map[string]any, 0, len(c.Subjects))
	for _, sub := range c.visibleSubjects() {
		n := 0
		for _, t := range c.subjectTopics(&sub) {
			_ = t
			n++
		}
		out = append(out, map[string]any{
			"id": sub.ID, "name": sub.Name, "icon": sub.Icon,
			"color": sub.Color, "intro": sub.Intro,
			"topicCount": n,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"subjects": out})
}

func (s *Server) handleSubject(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	id := r.PathValue("id")
	sub, ok := c.SubjectByID[id]
	if !ok || sub.Hidden {
		writeErr(w, http.StatusNotFound, "not_found", "学科不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subject": s.subjectView(c, sub)})
}

func (s *Server) handleTopics(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	q := r.URL.Query()
	subject := q.Get("subject")
	grade := q.Get("grade")
	kw := strings.ToLower(strings.TrimSpace(q.Get("q")))
	sortBy := q.Get("sort")
	page, size := pageArgs(r, 24, 100)

	list := make([]Topic, 0, len(c.Topics))
	for _, t := range c.visibleTopics() {
		if subject != "" && t.Subject != subject {
			continue
		}
		if grade != "" && !containsString(t.Grades, grade) {
			continue
		}
		if kw != "" && !strings.Contains(strings.ToLower(t.Name+" "+t.Brief+" "+t.SubjectName), kw) {
			continue
		}
		list = append(list, s.topicView(t))
	}
	switch sortBy {
	case "views", "hot":
		sort.SliceStable(list, func(i, j int) bool { return list[i].Views > list[j].Views })
	case "name":
		sort.SliceStable(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	default:
		sort.SliceStable(list, func(i, j int) bool { return list[i].Order < list[j].Order })
	}
	total := len(list)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": list[start:end], "total": total, "page": page, "size": size, "hasMore": end < total,
	})
}

// handleRecommend 个性化推荐：按「想学 / 在学 / 年级 / 观看进度 / 收藏」给知识点打分。
func (s *Server) handleRecommend(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	user := s.currentUser(w, r)
	hist := map[string]float64{}
	favs := map[string]bool{}
	var last *HistoryItem
	if user != nil {
		for _, h := range s.store.ListHistory(user.ID) {
			if last == nil {
				cp := h
				last = &cp
			}
			pct := 0.0
			if h.Duration > 0 {
				pct = h.Position / h.Duration
			}
			hist[h.TopicID] = pct
		}
		for _, f := range s.store.ListFavorites(user.ID) {
			favs[f.TopicID] = true
		}
	}
	gradeID := ""
	switch userGradeName(user) {
	case "高一":
		gradeID = "grade1"
	case "高二":
		gradeID = "grade2"
	case "高三":
		gradeID = "grade3"
	}
	type item struct {
		Topic   Topic  `json:"topic"`
		Score   int    `json:"-"`
		Reason  string `json:"reason"`
		Percent int    `json:"percent"`
	}
	items := []item{}
	for _, t := range c.visibleTopics() {
		score := 0
		reason := ""
		pct := hist[t.ID]
		if user != nil {
			if containsString(user.Goals, t.Subject) {
				score += 50
				reason = "想学 · " + t.SubjectName
			}
			if containsString(user.Learning, t.Subject) {
				score += 30
				if reason == "" {
					reason = "在学 · " + t.SubjectName
				}
			}
			if gradeID != "" && containsString(t.Grades, gradeID) {
				score += 20
			}
			if pct >= 0.95 {
				score -= 60
			} else if pct > 0.02 {
				score += 25
				if reason == "" {
					reason = "继续上次的学习"
				}
			}
			if favs[t.ID] {
				score += 15
				if reason == "" {
					reason = "我的收藏"
				}
			}
		}
		views := t.Views + s.store.Views(t.ID)
		if views/40 < 20 {
			score += views / 40
		} else {
			score += 20
		}
		if t.Hot {
			score += 6
		}
		if t.Featured {
			score += 3
		}
		if reason == "" {
			if t.Hot {
				reason = "热门知识点"
			} else {
				reason = "猜你想学"
			}
		}
		items = append(items, item{Topic: s.topicView(t), Score: score, Reason: reason, Percent: int(pct * 100)})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		return items[i].Topic.Views > items[j].Topic.Views
	})
	if len(items) > 12 {
		items = items[:12]
	}
	var continueItem map[string]any
	if last != nil {
		if t, ok := c.TopicByID[last.TopicID]; ok && !t.Hidden {
			pct := 0
			if last.Duration > 0 {
				pct = int(last.Position / last.Duration * 100)
			}
			continueItem = map[string]any{"topic": s.topicView(t), "position": last.Position, "duration": last.Duration, "percent": pct, "updatedAt": last.UpdatedAt}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "continue": continueItem, "personal": user != nil})
}

func userGradeName(u *PublicUser) string {
	if u == nil {
		return ""
	}
	return u.Grade
}

func (s *Server) handleTopic(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	id := r.PathValue("id")
	t, ok := c.TopicByID[id]
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	user := s.currentUser(w, r)
	isAdmin := user != nil && user.Role == RoleAdmin
	if t.Hidden && !isAdmin {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	tv := s.topicView(t)
	s.store.IncrViews(id)
	tv.Views++

	// 相关推荐：同学科其它知识点
	related := []Topic{}
	if sub, ok := c.SubjectByID[t.Subject]; ok {
		for _, tid := range append(append([]string{}, sub.Topics...), sub.Extra...) {
			if tid == id {
				continue
			}
			if rt, ok := c.TopicByID[tid]; ok && !rt.Hidden {
				related = append(related, s.topicView(rt))
				if len(related) >= 8 {
					break
				}
			}
		}
	}

	// 相关广告：按学科匹配，最多 2 条
	ads := []Ad{}
	for _, ad := range c.visibleAds() {
		if ad.Subject == t.Subject {
			ads = append(ads, ad)
		}
	}
	if len(ads) == 0 {
		ads = append(ads, c.visibleAds()...)
		if len(ads) > 2 {
			ads = ads[:2]
		}
	}

	quizzes := c.topicQuizzes(id, 0)
	// 若该知识点暂无专属题，则推荐同学科的题
	if len(quizzes) == 0 {
		for _, q := range c.Quizzes {
			if !q.Hidden && q.Subject == t.Subject {
				quizzes = append(quizzes, QuizPublic{ID: q.ID, Subject: q.Subject, Topic: q.Topic, Stem: q.Stem, Options: q.Options})
				if len(quizzes) >= 3 {
					break
				}
			}
		}
	}

	var progress *HistoryItem
	var note *Note
	favorited := false
	mastery := []int{}
	if user != nil {
		progress = s.store.GetHistory(user.ID, id)
		favorited = s.store.IsFavorite(user.ID, id)
		note = s.store.GetNote(user.ID, id)
		mastery = s.store.GetMastery(user.ID, id)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"topic":        tv,
		"subject":      c.SubjectByID[t.Subject],
		"related":      related,
		"quizzes":      quizzes,
		"ads":          ads,
		"favorited":    favorited,
		"progress":     progress,
		"note":         note,
		"mastery":      mastery,
		"commentCount": s.store.TopicCommentCount(id),
		"favCount":     s.store.FavoriteCount(id),
		"user":         user,
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	kw := strings.TrimSpace(r.URL.Query().Get("q"))
	res := map[string]any{
		"query": kw, "topics": []Topic{}, "quizzes": []QuizPublic{},
		"library": []LibraryDoc{}, "formulas": []Formula{},
	}
	if kw == "" {
		writeJSON(w, http.StatusOK, res)
		return
	}
	lower := strings.ToLower(kw)
	topics := []Topic{}
	for _, t := range c.visibleTopics() {
		hay := strings.ToLower(t.Name + " " + t.Brief + " " + t.SubjectName + " " + pointsText(t.Points))
		if strings.Contains(hay, lower) {
			topics = append(topics, s.topicView(t))
			if len(topics) >= 30 {
				break
			}
		}
	}
	quizzes := []QuizPublic{}
	for _, q := range c.Quizzes {
		if q.Hidden {
			continue
		}
		if strings.Contains(strings.ToLower(q.Stem+" "+strings.Join(q.Options, " ")), lower) {
			quizzes = append(quizzes, QuizPublic{ID: q.ID, Subject: q.Subject, Topic: q.Topic, Stem: q.Stem, Options: q.Options})
		}
	}
	lib := []LibraryDoc{}
	for _, d := range c.Library {
		if !d.Hidden && strings.Contains(strings.ToLower(d.Title+" "+d.Desc), lower) {
			lib = append(lib, d)
		}
	}
	formulas := []Formula{}
	for _, f := range c.Formulas {
		if strings.Contains(strings.ToLower(f.Name+" "+f.Expr+" "+f.Note+" "+f.Category), lower) {
			formulas = append(formulas, f)
		}
	}
	res["topics"] = topics
	res["quizzes"] = quizzes
	res["library"] = lib
	res["formulas"] = formulas
	res["total"] = len(topics) + len(quizzes) + len(lib) + len(formulas)
	writeJSON(w, http.StatusOK, res)
}

func pointsText(points []Point) string {
	parts := make([]string, 0, len(points))
	for _, p := range points {
		parts = append(parts, p.Text)
	}
	return strings.Join(parts, " ")
}

func (s *Server) handleGrades(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	out := make([]map[string]any, 0, len(gradeDefs))
	for _, g := range gradeDefs {
		out = append(out, map[string]any{
			"id": g.ID, "name": g.Name, "desc": g.Desc, "icon": g.Icon, "count": s.gradeCount(c, g.ID),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"grades": out})
}

func (s *Server) handleGrade(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	id := r.PathValue("id")
	var grade *Grade
	for i := range gradeDefs {
		if gradeDefs[i].ID == id {
			grade = &gradeDefs[i]
			break
		}
	}
	if grade == nil {
		writeErr(w, http.StatusNotFound, "not_found", "专题不存在")
		return
	}
	groups := []map[string]any{}
	total := 0
	for i := range c.Subjects {
		sub := &c.Subjects[i]
		if sub.Hidden {
			continue
		}
		items := []Topic{}
		for _, t := range c.subjectTopics(sub) {
			if containsString(t.Grades, id) {
				items = append(items, s.topicView(t))
			}
		}
		if len(items) == 0 {
			continue
		}
		total += len(items)
		groups = append(groups, map[string]any{
			"subject": map[string]any{
				"id": sub.ID, "name": sub.Name, "icon": sub.Icon, "color": sub.Color,
			},
			"topics": items,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"grade": grade, "groups": groups, "total": total,
	})
}

func (s *Server) handleQuizzes(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	q := r.URL.Query()
	subject := q.Get("subject")
	topic := q.Get("topic")
	limit, _ := strconv.Atoi(q.Get("limit"))
	list := []QuizPublic{}
	for _, quiz := range c.Quizzes {
		if quiz.Hidden {
			continue
		}
		if subject != "" && quiz.Subject != subject {
			continue
		}
		if topic != "" && quiz.Topic != topic {
			continue
		}
		list = append(list, QuizPublic{ID: quiz.ID, Subject: quiz.Subject, Topic: quiz.Topic, Stem: quiz.Stem, Options: quiz.Options})
		if limit > 0 && len(list) >= limit {
			break
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"quizzes": list, "total": len(list)})
}

type quizGradeRequest struct {
	Answers   map[string]int `json:"answers"`
	Subject   string         `json:"subject"`
	WrongMode bool           `json:"wrongMode"` // 错题重练模式：答对的题自动移出「未掌握」
}

func (s *Server) handleQuizGrade(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	user := s.currentUser(w, r)
	var req quizGradeRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if len(req.Answers) == 0 {
		writeErr(w, http.StatusBadRequest, "bad_request", "还没有作答")
		return
	}
	type detail struct {
		ID      string   `json:"id"`
		Stem    string   `json:"stem"`
		Options []string `json:"options"`
		Chosen  int      `json:"chosen"`
		Answer  int      `json:"answer"`
		Correct bool     `json:"correct"`
		Explain string   `json:"explain"`
		Subject string   `json:"subject"`
	}
	details := []detail{}
	correct := 0
	wrongIDs := []string{}
	correctIDs := []string{}
	choices := map[string]int{}
	ids := make([]string, 0, len(req.Answers))
	for id := range req.Answers {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		quiz, ok := c.QuizByID[id]
		if !ok || quiz.Hidden {
			continue
		}
		chosen := req.Answers[id]
		okAnswer := chosen == quiz.Answer
		if okAnswer {
			correct++
			correctIDs = append(correctIDs, id)
		} else {
			wrongIDs = append(wrongIDs, id)
			choices[id] = chosen
		}
		details = append(details, detail{
			ID: quiz.ID, Stem: quiz.Stem, Options: quiz.Options, Chosen: chosen,
			Answer: quiz.Answer, Correct: okAnswer, Explain: quiz.Explain, Subject: quiz.Subject,
		})
	}
	total := len(details)
	score := 0
	if total > 0 {
		score = correct * 100 / total
	}
	resp := map[string]any{
		"total": total, "correct": correct, "wrong": total - correct,
		"score": score, "details": details, "wrongIds": wrongIDs, "correctIds": correctIDs,
	}
	if user != nil && total > 0 {
		attempt := s.store.AddQuizAttempt(user.ID, req.Subject, total, correct)
		resp["attempt"] = attempt
		s.store.AddWrong(user.ID, wrongIDs, choices)
		if req.WrongMode {
			s.store.ResolveWrong(user.ID, correctIDs)
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleFormulas(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	cat := r.URL.Query().Get("category")
	cats := []string{}
	seen := map[string]bool{}
	for _, f := range c.Formulas {
		if !seen[f.Category] {
			seen[f.Category] = true
			cats = append(cats, f.Category)
		}
	}
	list := []Formula{}
	for _, f := range c.Formulas {
		if cat == "" || cat == "全部" || f.Category == cat {
			list = append(list, f)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": cats, "formulas": list, "total": len(list)})
}

func (s *Server) handleLibrary(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	user := s.currentUser(w, r)
	list := make([]libraryView, 0, len(c.Library))
	for i := range c.Library {
		if !c.Library[i].Hidden {
			list = append(list, s.libraryView(c, &c.Library[i], user))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"docs": list, "user": user})
}

func (s *Server) handleLibraryDoc(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	id := r.PathValue("id")
	doc, ok := c.LibraryByID[id]
	if !ok || doc.Hidden {
		writeErr(w, http.StatusNotFound, "not_found", "资料不存在")
		return
	}
	user := s.currentUser(w, r)
	view := s.libraryView(c, doc, user)
	body := c.LibraryContent[id]
	if view.Locked {
		writeJSON(w, http.StatusOK, map[string]any{
			"doc": view, "locked": true, "content": "", "preview": truncateRunes(body, 220),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"doc": view, "locked": false, "content": body})
}

func (s *Server) handleLibraryDownload(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	id := r.PathValue("id")
	doc, ok := c.LibraryByID[id]
	if !ok || doc.Hidden {
		writeErr(w, http.StatusNotFound, "not_found", "资料不存在")
		return
	}
	user := s.currentUser(w, r)
	if doc.VIP && !(user != nil && user.VIPActive) {
		writeErr(w, http.StatusForbidden, "vip_required", "该资料为 VIP 专享，请先开通 VIP")
		return
	}
	body := c.LibraryContent[id]
	if user != nil {
		s.store.AddDownload(user.ID, id)
	} else {
		s.store.AddDownload("", id)
	}
	filename := doc.Title + ".md"
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"doc-%s.md\"; filename*=UTF-8''%s", doc.ID, urlPathEscape(filename)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

func urlPathEscape(s string) string {
	// 标准库无 pathEscape 导出，这里手工做 RFC 3986 编码
	var b strings.Builder
	for _, c := range []byte(s) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// ---- 广告类接口 ----

func (s *Server) adExists(id string) bool {
	for _, ad := range s.ct().visibleAds() {
		if ad.ID == id {
			return true
		}
	}
	return false
}

func (s *Server) handleAdImpression(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !s.adExists(id) {
		writeErr(w, http.StatusNotFound, "not_found", "广告不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "stat": s.store.AdImpression(id)})
}

func (s *Server) handleAdClick(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !s.adExists(id) {
		writeErr(w, http.StatusNotFound, "not_found", "广告不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "stat": s.store.AdClick(id)})
}

func (s *Server) handleAdStats(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	stats := s.store.ListAdStats(c.Ads)
	type row struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Subtitle    string  `json:"subtitle"`
		Impressions int     `json:"impressions"`
		Clicks      int     `json:"clicks"`
		CTR         float64 `json:"ctr"`
		Poster      string  `json:"poster"`
		Link        string  `json:"link"`
	}
	rows := make([]row, 0, len(stats))
	for i, st := range stats {
		var ad Ad
		if i < len(c.Ads) {
			ad = c.Ads[i]
		}
		ctr := 0.0
		if st.Impressions > 0 {
			ctr = float64(st.Clicks) / float64(st.Impressions) * 100
		}
		rows = append(rows, row{ID: st.ID, Title: ad.Title, Subtitle: ad.Subtitle, Impressions: st.Impressions, Clicks: st.Clicks, CTR: ctr, Poster: ad.Poster, Link: ad.Link})
	}
	writeJSON(w, http.StatusOK, map[string]any{"stats": rows})
}

// ListAdStats 按广告顺序返回统计。
func (s *Store) ListAdStats(ads []Ad) []AdStat {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]AdStat, 0, len(ads))
	for _, ad := range ads {
		if st := s.d.AdStats[ad.ID]; st != nil {
			out = append(out, *st)
		} else {
			out = append(out, AdStat{ID: ad.ID})
		}
	}
	return out
}

// ---- APP 信息 ----

func (s *Server) handleAppInfo(w http.ResponseWriter, r *http.Request) {
	st := s.store.SettingsSnapshot()
	size := s.appSize
	if size == "" {
		size = "—"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name":       s.ct().Site.Name,
		"version":    "v" + st.App.Latest,
		"minVersion": "v" + st.App.Min,
		"size":       size,
		"updated":    st.App.Updated,
		"platform":   "Android 6.0+（API 23）",
		"package":    "com.qiuxi.studyhub",
		"force":      st.App.Force,
		"features": []string{
			"WebView 客户端直连本站正式服务器，桌面图标启动即学",
			"原生番茄钟：熄屏、锁屏后到点也会像闹钟一样响铃提醒",
			"长按视频 2 倍速、双击快进，播放器手感与网页版一致",
			"资料下载直接保存到手机「下载」目录（DownloadManager）",
			"登录后自动同步收藏、观看进度、答题记录与设置",
		},
		"changelog":   append([]string{"v" + st.App.Latest + "："}, st.App.Notes...),
		"downloadUrl": st.App.DownloadURL,
		"qrHint":      "安卓手机下载 APK 安装后打开即可使用；iPhone 可在 Safari 中点「分享 → 添加到主屏幕」以 PWA 方式使用",
	})
}
