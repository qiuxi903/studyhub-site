package main

import (
	"regexp"
	"sort"
	"strings"
	"time"
)

// SiteSettings 是管理后台「站点设置」的完整结构，保存在 store.json 里。
// 公开接口 /api/site 只输出 publicSettings() 里不敏感的部分。
type SiteSettings struct {
	SiteName          string          `json:"siteName"`
	Slogan            string          `json:"slogan"`
	ICP               string          `json:"icp"`
	Countdown         string          `json:"countdown"`
	AboutMD           string          `json:"aboutMd"`
	RegistrationOpen  bool            `json:"registrationOpen"`
	RegisterNotice    string          `json:"registerNotice"`
	CommentReview     bool            `json:"commentReview"`
	CommentCooldown   int             `json:"commentCooldown"`
	SensitiveWords    []string        `json:"sensitiveWords"`
	VipFreeEnabled    bool            `json:"vipFreeEnabled"`
	Maintenance       bool            `json:"maintenance"`
	MaintenanceNotice string          `json:"maintenanceNotice"`
	HotSearches       []string        `json:"hotSearches"`
	App               AppVersion      `json:"app"`
	Pomo              PomoDefaults    `json:"pomo"`
	Announcements     []*Announcement `json:"announcements"`
}

type AppVersion struct {
	Latest      string   `json:"latest"`
	Min         string   `json:"min"`
	Notes       []string `json:"notes"`
	Force       bool     `json:"force"`
	DownloadURL string   `json:"downloadUrl"`
	Updated     string   `json:"updated"`
}

type PomoDefaults struct {
	Focus     int `json:"focus"`
	Short     int `json:"short"`
	Long      int `json:"long"`
	LongEvery int `json:"longEvery"`
}

// Announcement 是站点公告：mode=bar 显示为顶部公告条，mode=popup 首页弹窗一次。
type Announcement struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Mode      string    `json:"mode"`
	Pinned    bool      `json:"pinned"`
	Active    bool      `json:"active"`
	StartAt   time.Time `json:"startAt,omitzero"`
	EndAt     time.Time `json:"endAt,omitzero"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func defaultSettings() *SiteSettings {
	return &SiteSettings{
		SiteName:          "非正常学习",
		Slogan:            "把不会的，变成会的",
		ICP:               "示例站点 · 仅供学习演示",
		Countdown:         "2027-06-07",
		RegistrationOpen:  true,
		CommentCooldown:   15,
		VipFreeEnabled:    true,
		MaintenanceNotice: "站点维护中，请稍后再来",
		HotSearches:       []string{"导数", "文言文", "牛顿定律", "光合作用", "数列", "电磁感应", "细胞结构", "英语语法"},
		App: AppVersion{
			Latest:      "1.1.0",
			Min:         "1.0.0",
			Notes:       []string{"新增原生番茄钟：熄屏、锁屏也能像闹钟一样响铃提醒", "长按视频 2 倍速、双击快进", "设置云端同步、消息中心、错题本、学习报告"},
			DownloadURL: "/downloads/studyhub-app.apk",
			Updated:     "2026-12-19",
		},
		Pomo: PomoDefaults{Focus: 25, Short: 5, Long: 15, LongEvery: 4},
	}
}

var (
	dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	verRe  = regexp.MustCompile(`^\d+(\.\d+){0,3}$`)
)

// normalizeSettings 在保存与读取时统一格式：去空白、限制长度与数量、保证版本号合法。
func normalizeSettings(s *SiteSettings) {
	s.SiteName = clip(strings.TrimSpace(s.SiteName), 30)
	s.Slogan = clip(strings.TrimSpace(s.Slogan), 60)
	s.ICP = clip(strings.TrimSpace(s.ICP), 80)
	if !dateRe.MatchString(s.Countdown) {
		s.Countdown = "2027-06-07"
	}
	s.RegisterNotice = clip(strings.TrimSpace(s.RegisterNotice), 200)
	if s.CommentCooldown < 0 || s.CommentCooldown > 600 {
		s.CommentCooldown = 15
	}
	s.SensitiveWords = cleanWordList(s.SensitiveWords, 200)
	s.MaintenanceNotice = clip(strings.TrimSpace(s.MaintenanceNotice), 200)
	if s.MaintenanceNotice == "" {
		s.MaintenanceNotice = "站点维护中，请稍后再来"
	}
	s.HotSearches = cleanWordList(s.HotSearches, 12)
	if !verRe.MatchString(s.App.Latest) {
		s.App.Latest = defaultSettings().App.Latest
	}
	if !verRe.MatchString(s.App.Min) {
		s.App.Min = "1.0.0"
	}
	s.App.Notes = cleanWordList(s.App.Notes, 30)
	if !strings.HasPrefix(s.App.DownloadURL, "/") && !strings.HasPrefix(s.App.DownloadURL, "http") {
		s.App.DownloadURL = "/downloads/studyhub-app.apk"
	}
	if s.Pomo.Focus < 1 || s.Pomo.Focus > 180 {
		s.Pomo.Focus = 25
	}
	if s.Pomo.Short < 1 || s.Pomo.Short > 60 {
		s.Pomo.Short = 5
	}
	if s.Pomo.Long < 1 || s.Pomo.Long > 90 {
		s.Pomo.Long = 15
	}
	if s.Pomo.LongEvery < 2 || s.Pomo.LongEvery > 8 {
		s.Pomo.LongEvery = 4
	}
	for _, a := range s.Announcements {
		normalizeAnnouncement(a)
	}
}

func normalizeAnnouncement(a *Announcement) {
	a.Title = clip(strings.TrimSpace(a.Title), 60)
	a.Content = clip(strings.TrimSpace(a.Content), 2000)
	if a.Mode != "popup" {
		a.Mode = "bar"
	}
}

func clip(s string, maxRunes int) string {
	if len([]rune(s)) <= maxRunes {
		return s
	}
	return string([]rune(s)[:maxRunes])
}

// cleanWordList 去空、去重并限制条数。
func cleanWordList(list []string, max int) []string {
	out := make([]string, 0, len(list))
	seen := map[string]bool{}
	for _, w := range list {
		w = strings.TrimSpace(w)
		if w == "" || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, clip(w, 60))
		if len(out) >= max {
			break
		}
	}
	return out
}

// ActiveAnnouncements 返回当前处于生效时间内的公告，置顶优先、时间倒序。
func (s *SiteSettings) ActiveAnnouncements() []*Announcement {
	now := time.Now()
	out := []*Announcement{}
	for _, a := range s.Announcements {
		if !a.Active {
			continue
		}
		if !a.StartAt.IsZero() && now.Before(a.StartAt) {
			continue
		}
		if !a.EndAt.IsZero() && now.After(a.EndAt) {
			continue
		}
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Pinned != out[j].Pinned {
			return out[i].Pinned
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

// publicSettings 输出给前台 /api/site 的公开设置。
func (s *SiteSettings) publicSettings() map[string]any {
	anns := s.ActiveAnnouncements()
	list := make([]map[string]any, 0, len(anns))
	for _, a := range anns {
		list = append(list, map[string]any{
			"id": a.ID, "title": a.Title, "content": a.Content, "mode": a.Mode, "pinned": a.Pinned,
			"createdAt": a.CreatedAt, "updatedAt": a.UpdatedAt,
		})
	}
	return map[string]any{
		"site": map[string]string{
			"name": s.SiteName, "slogan": s.Slogan, "icp": s.ICP, "countdown": s.Countdown,
		},
		"aboutMd":           s.AboutMD,
		"registrationOpen":  s.RegistrationOpen,
		"registerNotice":    s.RegisterNotice,
		"vipFreeEnabled":    s.VipFreeEnabled,
		"hotSearches":       s.HotSearches,
		"maintenance":       s.Maintenance,
		"maintenanceNotice": s.MaintenanceNotice,
		"app": map[string]any{
			"latest": s.App.Latest, "min": s.App.Min, "notes": s.App.Notes, "force": s.App.Force,
			"downloadUrl": s.App.DownloadURL, "updated": s.App.Updated,
		},
		"pomo":          s.Pomo,
		"announcements": list,
		"commentReview": s.CommentReview,
	}
}

// UserSettings 是每个用户的个人设置（登录用户存云端，未登录时前端存本地）。
type UserSettings struct {
	Speed          float64 `json:"speed"`          // 默认倍速
	AutoNext       bool    `json:"autoNext"`       // 播完自动播下一个
	Skip           int     `json:"skip"`           // 双击快进/后退秒数
	LongPressSpeed float64 `json:"longPressSpeed"` // 长按临时倍速
	Volume         float64 `json:"volume"`
	Muted          bool    `json:"muted"`
	GestureSeek    bool    `json:"gestureSeek"` // 触屏滑动调节
	Compact        bool    `json:"compact"`     // 紧凑模式
	ReduceMotion   bool    `json:"reduceMotion"`
	FontScale      string  `json:"fontScale"` // small | normal | large
	PomoSound      bool    `json:"pomoSound"`
	DesktopNotify  bool    `json:"desktopNotify"`
	UpdateRemind   bool    `json:"updateRemind"`
	HomeAds        bool    `json:"homeAds"` // 首页悬浮广告
	PomoFocus      int     `json:"pomoFocus"`
	PomoShort      int     `json:"pomoShort"`
	PomoLong       int     `json:"pomoLong"`
	LongEvery      int     `json:"longEvery"`
	AutoBreak      bool    `json:"autoBreak"` // 专注结束自动开始休息
	AutoFocus      bool    `json:"autoFocus"` // 休息结束自动开始专注
}

func defaultUserSettings() UserSettings {
	return UserSettings{
		Speed: 1, AutoNext: true, Skip: 10, LongPressSpeed: 2, Volume: 1,
		GestureSeek: true, FontScale: "normal", PomoSound: true, UpdateRemind: true, HomeAds: true,
		PomoFocus: 25, PomoShort: 5, PomoLong: 15, LongEvery: 4, AutoBreak: true,
	}
}

// normalize 校验并夹紧每个字段，保证云端保存的设置始终合法。
func (u *UserSettings) normalize() {
	def := defaultUserSettings()
	valid := false
	for _, s := range []float64{0.5, 0.75, 1, 1.25, 1.5, 2} {
		if u.Speed == s {
			valid = true
			break
		}
	}
	if !valid {
		u.Speed = def.Speed
	}
	valid = false
	for _, s := range []float64{1.5, 2, 3} {
		if u.LongPressSpeed == s {
			valid = true
			break
		}
	}
	if !valid {
		u.LongPressSpeed = def.LongPressSpeed
	}
	if u.Skip < 5 || u.Skip > 60 {
		u.Skip = def.Skip
	}
	if u.Volume < 0 || u.Volume > 1 {
		u.Volume = def.Volume
	}
	if u.FontScale != "small" && u.FontScale != "large" {
		u.FontScale = "normal"
	}
	if u.PomoFocus < 1 || u.PomoFocus > 180 {
		u.PomoFocus = def.PomoFocus
	}
	if u.PomoShort < 1 || u.PomoShort > 60 {
		u.PomoShort = def.PomoShort
	}
	if u.PomoLong < 1 || u.PomoLong > 90 {
		u.PomoLong = def.PomoLong
	}
	if u.LongEvery < 2 || u.LongEvery > 8 {
		u.LongEvery = def.LongEvery
	}
}
