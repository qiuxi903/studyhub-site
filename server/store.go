package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	RoleAdmin = "admin"
	RoleUser  = "user"

	webSessionTTL     = 30 * 24 * time.Hour // 网页版：30 天不活动后过期
	sessionRenewEvery = time.Hour           // 每次打开（距上次 >=1 小时）把网页会话续签到 30 天
)

type User struct {
	ID          string        `json:"id"`
	Username    string        `json:"username"`
	Nickname    string        `json:"nickname"`
	Salt        string        `json:"salt"`
	Hash        string        `json:"hash"`
	VIP         bool          `json:"vip"`
	VIPExpire   time.Time     `json:"vipExpire,omitzero"`
	CreatedAt   time.Time     `json:"createdAt"`
	Bio         string        `json:"bio,omitempty"`
	AvatarColor string        `json:"avatarColor,omitempty"`
	AvatarIcon  string        `json:"avatarIcon,omitempty"`
	Grade       string        `json:"grade,omitempty"`
	Learning    []string      `json:"learning,omitempty"` // 在学学科
	Goals       []string      `json:"goals,omitempty"`    // 想学学科
	Role        string        `json:"role,omitempty"`
	Banned      bool          `json:"banned,omitempty"`
	BannedUntil time.Time     `json:"bannedUntil,omitzero"`
	BanReason   string        `json:"banReason,omitempty"`
	LastSeenAt  time.Time     `json:"lastSeenAt,omitzero"`
	LastIP      string        `json:"lastIp,omitempty"`
	LastUA      string        `json:"lastUa,omitempty"`
	Onboarded   bool          `json:"onboarded"`
	Settings    *UserSettings `json:"settings,omitempty"`
	AdminNote   string        `json:"adminNote,omitempty"`
}

type PublicUser struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Nickname    string    `json:"nickname"`
	VIP         bool      `json:"vip"`
	VIPActive   bool      `json:"vipActive"`
	VIPExpire   time.Time `json:"vipExpire,omitzero"`
	CreatedAt   time.Time `json:"createdAt"`
	Bio         string    `json:"bio"`
	AvatarColor string    `json:"avatarColor"`
	AvatarIcon  string    `json:"avatarIcon"`
	Grade       string    `json:"grade"`
	Learning    []string  `json:"learning"`
	Goals       []string  `json:"goals"`
	Role        string    `json:"role"`
	Onboarded   bool      `json:"onboarded"`
}

// Session 是登录会话。网页版 30 天滑动过期；APP（Kind=app）永不过期（ExpiresAt 为零值）。
type Session struct {
	UserID    string    `json:"u"`
	Kind      string    `json:"k"`
	CreatedAt time.Time `json:"c"`
	LastSeen  time.Time `json:"s"`
	ExpiresAt time.Time `json:"e,omitzero"`
	IP        string    `json:"ip,omitempty"`
	UA        string    `json:"ua,omitempty"`
}

// UnmarshalJSON 兼容旧版数据：早期 sessions 是 token -> userId 的字符串映射，这里直接迁移成网页会话。
func (s *Session) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) > 0 && b[0] == '"' {
		var uid string
		if err := json.Unmarshal(b, &uid); err != nil {
			return err
		}
		now := time.Now()
		*s = Session{UserID: uid, Kind: "web", CreatedAt: now, LastSeen: now, ExpiresAt: now.Add(webSessionTTL)}
		return nil
	}
	type alias Session
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*s = Session(a)
	return nil
}

type SessionView struct {
	SID       string    `json:"sid"`
	Kind      string    `json:"kind"`
	IP        string    `json:"ip"`
	UA        string    `json:"ua"`
	CreatedAt time.Time `json:"createdAt"`
	LastSeen  time.Time `json:"lastSeen"`
	ExpiresAt time.Time `json:"expiresAt,omitzero"`
	Permanent bool      `json:"permanent"`
	Current   bool      `json:"current,omitempty"`
}

type Favorite struct {
	TopicID string    `json:"topicId"`
	AddedAt time.Time `json:"addedAt"`
	Folder  string    `json:"folder,omitempty"`
	Note    string    `json:"note,omitempty"`
}

type HistoryItem struct {
	TopicID   string    `json:"topicId"`
	Position  float64   `json:"position"`
	Duration  float64   `json:"duration"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ReplyRef struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
}

type Comment struct {
	ID         string          `json:"id"`
	TopicID    string          `json:"topicId"`
	ParentID   string          `json:"parentId,omitempty"`
	RootID     string          `json:"rootId,omitempty"` // 回复所属的顶层评论
	UserID     string          `json:"userId,omitempty"`
	Nickname   string          `json:"nickname"`
	UserColor  string          `json:"userColor,omitempty"`
	UserIcon   string          `json:"userIcon,omitempty"`
	Role       string          `json:"role,omitempty"`
	VIP        bool            `json:"vip,omitempty"`
	Content    string          `json:"content"`
	CreatedAt  time.Time       `json:"createdAt"`
	EditedAt   time.Time       `json:"editedAt,omitzero"`
	Likes      int             `json:"likes"`
	Liked      bool            `json:"liked,omitempty"`
	LikedBy    map[string]bool `json:"likedBy,omitempty"`
	Status     string          `json:"status,omitempty"` // pending | hidden | deleted
	Pinned     bool            `json:"pinned,omitempty"`
	ReplyCount int             `json:"replyCount"`
	Replies    []*Comment      `json:"replies,omitempty"` // 列表接口里带的回复预览
	ReplyTo    *ReplyRef       `json:"replyTo,omitempty"`
	TopicName  string          `json:"topicName,omitempty"`
}

type Note struct {
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type WrongEntry struct {
	WrongCount int       `json:"wrongCount"`
	LastChoice int       `json:"lastChoice"`
	AddedAt    time.Time `json:"addedAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	Mastered   bool      `json:"mastered"`
	MasteredAt time.Time `json:"masteredAt,omitzero"`
}

type QuizAttempt struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Subject   string    `json:"subject"`
	Total     int       `json:"total"`
	Correct   int       `json:"correct"`
	Score     int       `json:"score"`
	CreatedAt time.Time `json:"createdAt"`
}

type Download struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	DocID     string    `json:"docId"`
	CreatedAt time.Time `json:"createdAt"`
}

type AdStat struct {
	ID          string `json:"id"`
	Impressions int    `json:"impressions"`
	Clicks      int    `json:"clicks"`
}

type PomoSession struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Minutes   int       `json:"minutes"`
	StartedAt time.Time `json:"startedAt"`
	EndedAt   time.Time `json:"endedAt"`
	Source    string    `json:"source,omitempty"` // web | app
}

type DayStat struct {
	Views        int `json:"views"`
	Comments     int `json:"comments"`
	QuizAttempts int `json:"quizAttempts"`
	Downloads    int `json:"downloads"`
	Logins       int `json:"logins"`
	PomoMinutes  int `json:"pomoMinutes"`
}

type Message struct {
	ID        string               `json:"id"`
	UserID    string               `json:"userId,omitempty"` // 空 = 全体广播
	Title     string               `json:"title"`
	Content   string               `json:"content"`
	Type      string               `json:"type,omitempty"` // admin | system | reply | like
	Key       string               `json:"key,omitempty"`  // 去重键（点赞/回复通知）
	Link      string               `json:"link,omitempty"`
	From      string               `json:"from,omitempty"`
	FromName  string               `json:"fromName,omitempty"`
	CreatedAt time.Time            `json:"createdAt"`
	ReadBy    map[string]time.Time `json:"readBy,omitempty"`
}

type Feedback struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId,omitempty"`
	Nickname  string    `json:"nickname,omitempty"`
	Content   string    `json:"content"`
	Contact   string    `json:"contact,omitempty"`
	Page      string    `json:"page,omitempty"`
	Device    string    `json:"device,omitempty"`
	Status    string    `json:"status"` // pending | done | ignored
	Reply     string    `json:"reply,omitempty"`
	Note      string    `json:"note,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Report struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"` // comment
	TargetID  string    `json:"targetId"`
	UserID    string    `json:"userId,omitempty"`
	Reason    string    `json:"reason"`
	Detail    string    `json:"detail,omitempty"`
	Status    string    `json:"status"` // pending | resolved | dismissed
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type AuditEntry struct {
	ID        string    `json:"id"`
	AdminID   string    `json:"adminId"`
	AdminName string    `json:"adminName"`
	Action    string    `json:"action"`
	Target    string    `json:"target,omitempty"`
	Detail    string    `json:"detail,omitempty"`
	IP        string    `json:"ip,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type LoginEntry struct {
	Time     time.Time `json:"time"`
	UserID   string    `json:"userId,omitempty"`
	Username string    `json:"username"`
	Success  bool      `json:"success"`
	IP       string    `json:"ip"`
	UA       string    `json:"ua,omitempty"`
	Reason   string    `json:"reason,omitempty"`
}

type storeData struct {
	Users        map[string]*User                   `json:"users"`
	Sessions     map[string]*Session                `json:"sessions"`
	Favorites    map[string][]Favorite              `json:"favorites"`
	History      map[string]map[string]*HistoryItem `json:"history"`
	Comments     []*Comment                         `json:"comments"`
	QuizAttempts []QuizAttempt                      `json:"quizAttempts"`
	Downloads    []Download                         `json:"downloads"`
	AdStats      map[string]*AdStat                 `json:"adStats"`
	TopicViews   map[string]int                     `json:"topicViews"`
	Notes        map[string]map[string]*Note        `json:"notes,omitempty"`
	Mastery      map[string]map[string][]int        `json:"mastery,omitempty"`
	WrongBook    map[string]map[string]*WrongEntry  `json:"wrongBook,omitempty"`
	Pomo         []*PomoSession                     `json:"pomo,omitempty"`
	Activity     map[string]map[string]int          `json:"activity,omitempty"`
	Daily        map[string]*DayStat                `json:"daily,omitempty"`
	Messages     []*Message                         `json:"messages,omitempty"`
	Feedback     []*Feedback                        `json:"feedback,omitempty"`
	Reports      []*Report                          `json:"reports,omitempty"`
	AuditLog     []*AuditEntry                      `json:"auditLog,omitempty"`
	LoginLog     []*LoginEntry                      `json:"loginLog,omitempty"`
	Settings     *SiteSettings                      `json:"settings,omitempty"`
	Overlay      *ContentOverlay                    `json:"overlay,omitempty"`
}

type Store struct {
	mu       sync.Mutex
	db       *sql.DB
	path     string // SQLite 数据库文件
	jsonPath string // 旧版 JSON 路径（启动时用于自动迁移）
	seq      int64  // 行序（保持列表的插入顺序）
	d        storeData
}

var (
	ErrUserExists    = errors.New("用户名已被注册")
	ErrBadCreds      = errors.New("用户名或密码错误")
	ErrWrongPassword = errors.New("原密码不正确")
	ErrNotFound      = errors.New("记录不存在")
	ErrInvalidInput  = errors.New("输入不合法")
	ErrLastAdmin     = errors.New("至少需要保留一名管理员")
	ErrSelfTarget    = errors.New("不能对自己执行该操作")
)

// BannedError 携带封禁原因与到期时间。
type BannedError struct {
	Reason string
	Until  time.Time
}

func (e *BannedError) Error() string {
	if e.Reason != "" {
		if e.Until.IsZero() {
			return "账号已被封禁：" + e.Reason
		}
		return "账号已被封禁至 " + e.Until.Local().Format("2006-01-02") + "：" + e.Reason
	}
	return "账号已被封禁"
}

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

func newToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// sid 是 token 的短摘要，后台用它标识/下线某个会话，而不暴露真实 token。
func sid(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])[:12]
}

func hashPassword(salt, pw string) string {
	h := sha256.Sum256([]byte(salt + ":" + pw))
	sum := h[:]
	for i := 0; i < 20000; i++ {
		n := sha256.Sum256(append(sum, []byte(salt)...))
		sum = n[:]
	}
	return hex.EncodeToString(sum)
}

func dayKey(t time.Time) string {
	return t.Local().Format("2006-01-02")
}

func openStore(path string, base *Content) (*Store, error) {
	dbPath, jsonPath := resolveStoragePaths(path)
	db, err := openSQLite(dbPath)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db, path: dbPath, jsonPath: jsonPath}
	s.initCollections()
	var count int
	if err := db.QueryRow(`SELECT COUNT(1) FROM docs`).Scan(&count); err != nil {
		db.Close()
		return nil, err
	}
	fresh := false
	if count == 0 {
		// 全新的库：优先从同目录旧版 store.json 自动迁移
		migrated, err := s.migrateLegacyJSON(base)
		if err != nil {
			db.Close()
			return nil, err
		}
		fresh = !migrated
	} else if err := s.loadAll(); err != nil {
		db.Close()
		return nil, err
	}
	s.fillDefaults(base)
	s.migrate(base)
	if fresh {
		if err := s.persistAll(); err != nil {
			db.Close()
			return nil, err
		}
	}
	// 把迁移清理同步到库（幂等）：指向已删除用户的会话、超上限的日志
	s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'sessions' AND ref <> '' AND ref NOT IN (SELECT id FROM docs WHERE coll = 'users')`)
	s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'audit' AND id NOT IN (SELECT id FROM docs WHERE coll = 'audit' ORDER BY seq DESC LIMIT 3000)`)
	s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'loginLog' AND id NOT IN (SELECT id FROM docs WHERE coll = 'loginLog' ORDER BY seq DESC LIMIT 3000)`)
	return s, nil
}

// migrate 做一次性的数据整理：删除示例账号、清理孤儿/过期会话、补全用户字段、裁剪日志。
func (s *Store) migrate(base *Content) {
	// 1) 示例账号（早期版本自动创建的 student / vip）不再提供：按「用户名 + 当时的签名或昵称」精确匹配后删除
	demo := map[string][2]string{
		"student": {"每天进步一点点，错题本是最好的老师。", "学霸小明"},
		"vip":     {"目标：清北见。欢迎一起交流学习方法。", "VIP学姐"},
	}
	for id, u := range s.d.Users {
		if marks, ok := demo[u.Username]; ok && (u.Bio == marks[0] || u.Nickname == marks[1]) {
			s.deleteUserLocked(id, true)
		}
	}
	// 1.1) 清理指向已不存在的知识点的个人数据
	topicOK := func(id string) bool {
		if _, ok := base.TopicByID[id]; ok {
			return true
		}
		s.d.Overlay.init()
		_, ok := s.d.Overlay.Topics[id]
		return ok
	}
	for uid, list := range s.d.Favorites {
		keep := list[:0]
		for _, f := range list {
			if topicOK(f.TopicID) {
				keep = append(keep, f)
			}
		}
		s.d.Favorites[uid] = keep
	}
	for _, m := range s.d.History {
		for tid := range m {
			if !topicOK(tid) {
				delete(m, tid)
			}
		}
	}
	for _, m := range s.d.Notes {
		for tid := range m {
			if !topicOK(tid) {
				delete(m, tid)
			}
		}
	}
	for _, m := range s.d.Mastery {
		for tid := range m {
			if !topicOK(tid) {
				delete(m, tid)
			}
		}
	}
	// 2) 会话：清掉无对应用户、已过期的
	now := time.Now()
	for tok, sess := range s.d.Sessions {
		u, ok := s.d.Users[sess.UserID]
		if !ok {
			delete(s.d.Sessions, tok)
			continue
		}
		if !sess.ExpiresAt.IsZero() && now.After(sess.ExpiresAt) {
			delete(s.d.Sessions, tok)
			continue
		}
		if sess.Kind == "" {
			sess.Kind = "web"
		}
		if sess.IP == "" {
			sess.IP = u.LastIP
		}
	}
	// 3) 用户字段补全
	for _, u := range s.d.Users {
		if u.Role != RoleAdmin {
			u.Role = RoleUser
		}
		if u.Learning == nil {
			u.Learning = []string{}
		}
		if u.Goals == nil {
			u.Goals = []string{}
		}
		if u.Settings != nil {
			u.Settings.normalize()
		}
	}
	// 4) 老评论补默认状态
	for _, c := range s.d.Comments {
		if c.LikedBy == nil {
			c.LikedBy = map[string]bool{}
		}
	}
	// 5) 活跃记录只保留最近 400 天；日志裁剪
	for _, m := range s.d.Activity {
		for day := range m {
			if day < dayKey(now.AddDate(0, 0, -400)) {
				delete(m, day)
			}
		}
	}
	for day := range s.d.Daily {
		if day < dayKey(now.AddDate(0, 0, -400)) {
			delete(s.d.Daily, day)
		}
	}
	trimTail(&s.d.AuditLog, 3000)
	trimTail(&s.d.LoginLog, 3000)
}

func trimTail[T any](list *[]T, max int) {
	if len(*list) > max {
		*list = (*list)[len(*list)-max:]
	}
}

// Raw 导出整份数据（管理员备份用，保持 JSON 便于查看）。
func (s *Store) Raw() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return json.MarshalIndent(s.d, "", "  ")
}

// DataBytes 返回 SQLite 数据库当前占用（含 WAL 文件，WAL 里可能还有尚未 checkpoint 的数据）。
func (s *Store) DataBytes() int64 {
	var n int64
	for _, p := range []string{s.path, s.path + "-wal"} {
		if st, err := os.Stat(p); err == nil {
			n += st.Size()
		}
	}
	return n
}

// DBDialect 返回实际使用的存储文件路径（启动日志展示用）。
func (s *Store) DBDialect() string {
	return s.path
}

func publicUser(u *User) PublicUser {
	if u == nil {
		return PublicUser{Learning: []string{}, Goals: []string{}}
	}
	color := u.AvatarColor
	if color == "" {
		color = "#5b8cff"
	}
	icon := u.AvatarIcon
	if icon == "" {
		icon = "user"
	}
	role := u.Role
	if role != RoleAdmin {
		role = RoleUser
	}
	learning := u.Learning
	if learning == nil {
		learning = []string{}
	}
	goals := u.Goals
	if goals == nil {
		goals = []string{}
	}
	return PublicUser{
		ID: u.ID, Username: u.Username, Nickname: u.Nickname,
		VIP: u.VIP, VIPActive: u.VIP && time.Now().Before(u.VIPExpire),
		VIPExpire: u.VIPExpire, CreatedAt: u.CreatedAt,
		Bio: u.Bio, AvatarColor: color, AvatarIcon: icon, Grade: u.Grade,
		Learning: learning, Goals: goals, Role: role, Onboarded: u.Onboarded,
	}
}

// ---- 活跃 / 每日统计 ----

func (s *Store) dayStat(day string) *DayStat {
	st := s.d.Daily[day]
	if st == nil {
		st = &DayStat{}
		s.d.Daily[day] = st
	}
	return st
}

// markActivity 记录用户当天活跃（用于连续学习天数、日活统计）。调用方需持有锁。
func (s *Store) markActivity(userID string, now time.Time) {
	if userID == "" {
		return
	}
	m := s.d.Activity[userID]
	if m == nil {
		m = map[string]int{}
		s.d.Activity[userID] = m
	}
	day := dayKey(now)
	m[day]++
	if len(m) > 400 {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys[:len(keys)-366] {
			delete(m, k)
		}
	}
}

func (s *Store) TouchActivity(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.markActivity(userID, now)
	s.putActivity(userID, dayKey(now))
}

// ---- 用户 ----

func (s *Store) adminCountLocked() int {
	n := 0
	for _, u := range s.d.Users {
		if u.Role == RoleAdmin {
			n++
		}
	}
	return n
}

func (s *Store) HasAdmin() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.adminCountLocked() > 0
}

// HasOtherAdmin 判断除 userID 之外是否还有其他管理员。
func (s *Store) HasOtherAdmin(userID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.d.Users {
		if u.Role == RoleAdmin && u.ID != userID {
			return true
		}
	}
	return false
}

// CreateUser 创建用户；站点还没有管理员时，第一个注册的人自动成为管理员。
func (s *Store) CreateUser(username, password, nickname, ip, ua string) (*User, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.d.Users {
		if strings.EqualFold(u.Username, username) {
			return nil, false, ErrUserExists
		}
	}
	salt := newID("")
	id := newID("u_")
	if nickname == "" {
		nickname = username
	}
	role := RoleUser
	if s.adminCountLocked() == 0 {
		role = RoleAdmin
	}
	now := time.Now()
	u := &User{ID: id, Username: username, Nickname: nickname, Salt: salt, Hash: hashPassword(salt, password),
		CreatedAt: now, Role: role, Learning: []string{}, Goals: []string{}, LastSeenAt: now, LastIP: ip, LastUA: ua}
	s.d.Users[id] = u
	day := dayKey(now)
	s.dayStat(day).Logins++
	s.markActivity(id, now)
	s.putUser(u)
	s.putDay(day)
	s.putActivity(id, day)
	return u, role == RoleAdmin, nil
}

func (s *Store) FindUserByUsername(name string) *User {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.d.Users {
		if strings.EqualFold(u.Username, name) {
			cp := *u
			return &cp
		}
	}
	return nil
}

func (s *Store) FindUserByID(id string) *User {
	s.mu.Lock()
	defer s.mu.Unlock()
	if u, ok := s.d.Users[id]; ok {
		cp := *u
		return &cp
	}
	return nil
}

func (s *Store) Authenticate(username, password string) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.d.Users {
		if strings.EqualFold(u.Username, username) {
			if u.Hash != hashPassword(u.Salt, password) {
				return nil, ErrBadCreds
			}
			if u.Banned && (u.BannedUntil.IsZero() || time.Now().Before(u.BannedUntil)) {
				return nil, &BannedError{Reason: u.BanReason, Until: u.BannedUntil}
			}
			cp := *u
			return &cp, nil
		}
	}
	// 用户不存在时也做一次哈希，避免用响应时间探测用户名
	hashPassword("timing-equalizer", password)
	return nil, ErrBadCreds
}

// SetRole 设置角色；不允许把最后一名管理员降级。
func (s *Store) SetRole(userID, role string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return ErrNotFound
	}
	if role != RoleAdmin {
		role = RoleUser
	}
	if u.Role == RoleAdmin && role != RoleAdmin && s.adminCountLocked() <= 1 {
		return ErrLastAdmin
	}
	u.Role = role
	s.putUser(u)
	return nil
}

// SetBan 封禁（days=0 为永久）或解封；封禁时踢掉该用户的全部会话。
func (s *Store) SetBan(userID string, banned bool, days int, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return ErrNotFound
	}
	u.Banned = banned
	u.BanReason = clip(strings.TrimSpace(reason), 200)
	u.BannedUntil = time.Time{}
	if banned && days > 0 {
		u.BannedUntil = time.Now().AddDate(0, 0, days)
	}
	if banned {
		for tok, sess := range s.d.Sessions {
			if sess.UserID == userID {
				delete(s.d.Sessions, tok)
			}
		}
		s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'sessions' AND ref = ?`, userID)
	}
	s.putUser(u)
	return nil
}

func (s *Store) isBannedLocked(u *User) bool {
	return u.Banned && (u.BannedUntil.IsZero() || time.Now().Before(u.BannedUntil))
}

// SetPassword 管理员直接重置密码（重新生成盐），并踢掉该用户全部会话。
func (s *Store) SetPassword(userID, password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return ErrNotFound
	}
	u.Salt = newID("")
	u.Hash = hashPassword(u.Salt, password)
	for tok, sess := range s.d.Sessions {
		if sess.UserID == userID {
			delete(s.d.Sessions, tok)
		}
	}
	s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'sessions' AND ref = ?`, userID)
	s.putUser(u)
	return nil
}

// ChangePassword 校验原密码后更新为新密码（重新生成盐值），当前登录状态保持不变。
func (s *Store) ChangePassword(userID, oldPassword, newPassword string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return ErrNotFound
	}
	if u.Hash != hashPassword(u.Salt, oldPassword) {
		return ErrWrongPassword
	}
	u.Salt = newID("")
	u.Hash = hashPassword(u.Salt, newPassword)
	s.putUser(u)
	return nil
}

// ProfileInput 是资料字段的可选集合；Learning/Goals 为 nil 表示不修改。
type ProfileInput struct {
	Nickname    *string
	Bio         *string
	AvatarColor *string
	AvatarIcon  *string
	Grade       *string
	Learning    []string
	Goals       []string
}

func (s *Store) UpdateProfile(userID string, in ProfileInput) (*PublicUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return nil, ErrNotFound
	}
	if in.Nickname != nil {
		u.Nickname = *in.Nickname
	}
	if in.Bio != nil {
		u.Bio = *in.Bio
	}
	if in.AvatarColor != nil {
		u.AvatarColor = *in.AvatarColor
	}
	if in.AvatarIcon != nil {
		u.AvatarIcon = *in.AvatarIcon
	}
	if in.Grade != nil {
		u.Grade = *in.Grade
	}
	if in.Learning != nil {
		u.Learning = in.Learning
	}
	if in.Goals != nil {
		u.Goals = in.Goals
	}
	if in.Nickname != nil || in.AvatarColor != nil || in.AvatarIcon != nil {
		for _, c := range s.d.Comments {
			if c.UserID == userID {
				c.Nickname = u.Nickname
				c.UserColor = u.AvatarColor
				c.UserIcon = u.AvatarIcon
				s.putComment(c)
			}
		}
	}
	s.putUser(u)
	p := publicUser(u)
	return &p, nil
}

// SetOnboarding 完成注册后的学习画像引导。
func (s *Store) SetOnboarding(userID, grade string, learning, goals []string) (*PublicUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return nil, ErrNotFound
	}
	u.Grade = grade
	u.Learning = learning
	u.Goals = goals
	u.Onboarded = true
	s.putUser(u)
	p := publicUser(u)
	return &p, nil
}

// UserSettings 返回云端设置；从未保存过时 returned=false，并给出默认值供前端合并。
func (s *Store) UserSettings(userID string) (UserSettings, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok || u.Settings == nil {
		return defaultUserSettings(), false
	}
	cp := *u.Settings
	return cp, true
}

func (s *Store) SaveUserSettings(userID string, in UserSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return ErrNotFound
	}
	in.normalize()
	u.Settings = &in
	s.putUser(u)
	return nil
}

func (s *Store) SetVIP(userID string, days int) (*PublicUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return nil, ErrNotFound
	}
	base := time.Now()
	if u.VIP && u.VIPExpire.After(base) {
		base = u.VIPExpire
	}
	u.VIP = true
	if days <= 0 {
		u.VIPExpire = base.AddDate(100, 0, 0)
	} else {
		u.VIPExpire = base.AddDate(0, 0, days)
	}
	s.putUser(u)
	p := publicUser(u)
	return &p, nil
}

func (s *Store) RevokeVIP(userID string) (*PublicUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return nil, ErrNotFound
	}
	u.VIP = false
	u.VIPExpire = time.Time{}
	s.putUser(u)
	p := publicUser(u)
	return &p, nil
}

func (s *Store) IsVIP(userID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	return ok && u.VIP && time.Now().Before(u.VIPExpire)
}

// DeleteUser 删除账号及个人数据；purgeContent=true 时连评论一起删，否则匿名化评论。
func (s *Store) DeleteUser(userID string, purgeContent bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.d.Users[userID]; !ok {
		return ErrNotFound
	}
	// 记录需要保留并匿名化的评论 / 反馈（deleteUserLocked 之后 UserID 已被清空）
	var keptComments []*Comment
	if !purgeContent {
		for _, c := range s.d.Comments {
			if c.UserID == userID {
				keptComments = append(keptComments, c)
			}
		}
	}
	var keptFeedback []*Feedback
	for _, f := range s.d.Feedback {
		if f.UserID == userID {
			keptFeedback = append(keptFeedback, f)
		}
	}
	s.deleteUserLocked(userID, purgeContent)
	for _, c := range keptComments {
		s.putComment(c)
	}
	for _, f := range keptFeedback {
		s.putFeedback(f)
	}
	s.deleteUserRows(userID)
	return nil
}

func (s *Store) deleteUserLocked(userID string, purgeContent bool) {
	delete(s.d.Users, userID)
	delete(s.d.Favorites, userID)
	delete(s.d.History, userID)
	delete(s.d.Notes, userID)
	delete(s.d.Mastery, userID)
	delete(s.d.WrongBook, userID)
	delete(s.d.Activity, userID)
	for tok, sess := range s.d.Sessions {
		if sess.UserID == userID {
			delete(s.d.Sessions, tok)
		}
	}
	keepPomo := s.d.Pomo[:0]
	for _, p := range s.d.Pomo {
		if p.UserID != userID {
			keepPomo = append(keepPomo, p)
		}
	}
	s.d.Pomo = keepPomo
	keepQuiz := s.d.QuizAttempts[:0]
	for _, a := range s.d.QuizAttempts {
		if a.UserID != userID {
			keepQuiz = append(keepQuiz, a)
		}
	}
	s.d.QuizAttempts = keepQuiz
	keepDl := s.d.Downloads[:0]
	for _, d := range s.d.Downloads {
		if d.UserID != userID {
			keepDl = append(keepDl, d)
		}
	}
	s.d.Downloads = keepDl
	keepMsg := s.d.Messages[:0]
	for _, m := range s.d.Messages {
		if m.UserID != userID {
			keepMsg = append(keepMsg, m)
		}
	}
	s.d.Messages = keepMsg
	// 评论：有回复的保留占位，避免楼中楼断链
	if purgeContent {
		keep := s.d.Comments[:0]
		for _, c := range s.d.Comments {
			if c.UserID != userID {
				keep = append(keep, c)
			}
		}
		s.d.Comments = keep
	} else {
		for _, c := range s.d.Comments {
			if c.UserID == userID {
				c.UserID = ""
				c.Nickname = "已注销用户"
				c.UserColor = ""
				c.UserIcon = ""
				c.Role = ""
				c.VIP = false
			}
		}
	}
	for _, f := range s.d.Feedback {
		if f.UserID == userID {
			f.UserID = ""
			f.Nickname = "已注销用户"
		}
	}
}

// ---- 会话 ----

// CreateSession 新建会话。kind="app"（Android 客户端）永不过期；其余为 30 天滑动过期的网页会话。
func (s *Store) CreateSession(userID, kind, ip, ua string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tok := newToken()
	now := time.Now()
	sess := &Session{UserID: userID, Kind: kind, CreatedAt: now, LastSeen: now, IP: ip, UA: ua}
	if kind != "app" {
		sess.Kind = "web"
		sess.ExpiresAt = now.Add(webSessionTTL)
	}
	s.d.Sessions[tok] = sess
	if u, ok := s.d.Users[userID]; ok {
		u.LastSeenAt = now
		u.LastIP = ip
		u.LastUA = ua
		s.putUser(u)
	}
	s.putSession(tok, sess)
	return tok, nil
}

// Auth 用 token 解析当前登录用户，并顺带处理：过期清理、APP 会话升级为永久、
// 网页会话 30 天滑动续签（距上次访问 >= 1 小时即续签，相当于「每次打开续签」）。
// renewed=true 时调用方需要重新下发 Cookie。
func (s *Store) Auth(tok, ip, ua string, appClient bool) (pub *PublicUser, kind string, renewed bool) {
	if tok == "" {
		return nil, "", false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.d.Sessions[tok]
	if !ok {
		return nil, "", false
	}
	now := time.Now()
	u, ok := s.d.Users[sess.UserID]
	if !ok || s.isBannedLocked(u) {
		delete(s.d.Sessions, tok)
		s.delRow("sessions", tok, "")
		return nil, "", false
	}
	if sess.Kind == "" {
		sess.Kind = "web"
	}
	if appClient && sess.Kind != "app" {
		// 旧版本地登录态在 APP 里被使用：升级为永久会话
		sess.Kind = "app"
		sess.ExpiresAt = time.Time{}
		renewed = true
	} else if !sess.ExpiresAt.IsZero() && now.After(sess.ExpiresAt) {
		delete(s.d.Sessions, tok)
		s.delRow("sessions", tok, "")
		return nil, "", false
	}
	if !renewed && now.Sub(sess.LastSeen) >= sessionRenewEvery {
		sess.LastSeen = now
		sess.IP = ip
		sess.UA = ua
		if sess.Kind == "web" {
			sess.ExpiresAt = now.Add(webSessionTTL)
			renewed = true
		}
		u.LastSeenAt = now
		u.LastIP = ip
		u.LastUA = ua
		s.markActivity(u.ID, now)
		s.putSession(tok, sess)
		s.putUser(u)
		s.putActivity(u.ID, dayKey(now))
	} else if renewed {
		sess.LastSeen = now
		u.LastSeenAt = now
		s.putSession(tok, sess)
		s.putUser(u)
	}
	p := publicUser(u)
	return &p, sess.Kind, renewed
}

func (s *Store) DeleteSession(tok string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.d.Sessions, tok)
	s.delRow("sessions", tok, "")
}

func (s *Store) DeleteUserSessions(userID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for tok, sess := range s.d.Sessions {
		if sess.UserID == userID {
			delete(s.d.Sessions, tok)
			n++
		}
	}
	s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'sessions' AND ref = ?`, userID)
	return n
}

func (s *Store) DeleteSessionBySID(target string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for tok := range s.d.Sessions {
		if sid(tok) == target {
			delete(s.d.Sessions, tok)
			s.delRow("sessions", tok, "")
			return true
		}
	}
	return false
}

func (s *Store) ListSessions(userID, currentToken string) []SessionView {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []SessionView{}
	for tok, sess := range s.d.Sessions {
		if sess.UserID != userID {
			continue
		}
		out = append(out, SessionView{
			SID: sid(tok), Kind: sess.Kind, IP: sess.IP, UA: sess.UA,
			CreatedAt: sess.CreatedAt, LastSeen: sess.LastSeen, ExpiresAt: sess.ExpiresAt,
			Permanent: sess.Kind == "app", Current: tok == currentToken,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastSeen.After(out[j].LastSeen) })
	return out
}

func (s *Store) SessionCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.d.Sessions)
}

// ---- 日志 ----

func (s *Store) audit(admin *PublicUser, action, target, detail, ip string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := ""
	id := ""
	if admin != nil {
		name, id = admin.Nickname, admin.ID
	}
	entry := &AuditEntry{
		ID: newID("a_"), AdminID: id, AdminName: name, Action: action, Target: target, Detail: clip(detail, 500), IP: ip, CreatedAt: time.Now(),
	}
	s.d.AuditLog = append(s.d.AuditLog, entry)
	s.putAudit(entry)
	if len(s.d.AuditLog) > 3000 {
		n := len(s.d.AuditLog) - 3000
		removed := make([]string, 0, n)
		for _, a := range s.d.AuditLog[:n] {
			removed = append(removed, a.ID)
		}
		s.d.AuditLog = s.d.AuditLog[n:]
		s.trimLogRows("audit", removed)
	}
}

func (s *Store) loginLog(userID, username string, success bool, ip, ua, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := &LoginEntry{
		Time: time.Now(), UserID: userID, Username: clip(username, 40), Success: success, IP: ip, UA: shortUA(ua), Reason: reason,
	}
	s.d.LoginLog = append(s.d.LoginLog, entry)
	s.putLogin(entry)
	if len(s.d.LoginLog) > 3000 {
		n := len(s.d.LoginLog) - 3000
		removed := make([]string, 0, n)
		for _, l := range s.d.LoginLog[:n] {
			removed = append(removed, loginRowID(l))
		}
		s.d.LoginLog = s.d.LoginLog[n:]
		s.trimLogRows("loginLog", removed)
	}
	if success {
		day := dayKey(time.Now())
		s.dayStat(day).Logins++
		s.putDay(day)
	}
}

// ---- 站点设置 ----

// SettingsSnapshot 返回站点设置的值拷贝。切片字段视为只读：修改时整体替换，不做原地改动。
func (s *Store) SettingsSnapshot() SiteSettings {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *s.d.Settings
	return cp
}

func (s *Store) SaveSettings(in *SiteSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	normalizeSettings(in)
	s.d.Settings = in
	s.putRow("meta", "settings", "", "", in)
	return nil
}
