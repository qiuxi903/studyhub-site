package main

// SQLite 存储层：使用纯 Go 驱动 modernc.org/sqlite（不需要 CGO，交叉编译与 Alpine 镜像都能用）。
//
// 数据模型沿用原来的集合结构，但持久化方式从「整份 JSON 重写」改成「按行写入」：
// 每个集合的每条记录是一行 docs(coll,id,sub,ref,seq,doc)，doc 里是该记录的 JSON。
// 这样一次播放进度上报只 UPSERT 一行，而不是序列化 + 写整个库；多行修改放在一个事务里。
//
// 启动时如果数据目录里还有旧版的 store.json，会自动导入到这个库，
// 并把旧文件重命名为 store.json.migrated-<时间>（不会重复导入）。

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const sqliteSchema = `
CREATE TABLE IF NOT EXISTS docs (
  coll TEXT NOT NULL,
  id   TEXT NOT NULL,
  sub  TEXT NOT NULL DEFAULT '',
  ref  TEXT NOT NULL DEFAULT '',
  seq  INTEGER NOT NULL DEFAULT 0,
  doc  TEXT NOT NULL,
  PRIMARY KEY (coll, id, sub)
);
CREATE INDEX IF NOT EXISTS idx_docs_ref ON docs(ref);
CREATE INDEX IF NOT EXISTS idx_docs_coll_seq ON docs(coll, seq);
`

// docRow 是一行待写入的记录。
type docRow struct {
	coll string
	id   string
	sub  string
	ref  string
	doc  any
}

// resolveStoragePaths 把 -data 参数解释成（SQLite 文件，旧版 JSON 文件）两个路径：
//   - 以 .db / .sqlite / .sqlite3 结尾：直接当数据库，旧 JSON 取同名 store.json
//   - 其他（兼容旧的 store.json 配置）：JSON 原路径，数据库换成同目录同名 .db
//
// 这样现有 systemd / docker compose 里的 -data /app/data/store.json 不用改，
// 升级后自动变成 /app/data/store.db，并从旧 JSON 迁移数据。
func resolveStoragePaths(p string) (dbPath, jsonPath string) {
	ext := strings.ToLower(filepath.Ext(p))
	base := strings.TrimSuffix(p, filepath.Ext(p))
	switch ext {
	case ".db", ".sqlite", ".sqlite3":
		return p, filepath.Join(filepath.Dir(p), "store.json")
	case ".json":
		return base + ".db", p
	}
	return p + ".db", p + ".json"
}

func openSQLite(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	// 单进程、写少读多：一个连接即可，避免 SQLITE_BUSY；WAL 让读写互不阻塞。
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA temp_store=MEMORY",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	if _, err := db.Exec(sqliteSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create schema: %w", err)
	}
	return db, nil
}

// initCollections 初始化内存集合（与旧版 openStore 的默认值一致）。
func (s *Store) initCollections() {
	s.d = storeData{
		Users:        map[string]*User{},
		Sessions:     map[string]*Session{},
		Favorites:    map[string][]Favorite{},
		History:      map[string]map[string]*HistoryItem{},
		Comments:     []*Comment{},
		QuizAttempts: []QuizAttempt{},
		Downloads:    []Download{},
		AdStats:      map[string]*AdStat{},
		TopicViews:   map[string]int{},
		Notes:        map[string]map[string]*Note{},
		Mastery:      map[string]map[string][]int{},
		WrongBook:    map[string]map[string]*WrongEntry{},
		Activity:     map[string]map[string]int{},
		Daily:        map[string]*DayStat{},
	}
}

// fillDefaults 补齐设置、覆盖层、广告统计等默认值（旧版 openStore 里的那一段）。
func (s *Store) fillDefaults(base *Content) {
	if s.d.Users == nil {
		s.d.Users = map[string]*User{}
	}
	if s.d.Sessions == nil {
		s.d.Sessions = map[string]*Session{}
	}
	if s.d.Favorites == nil {
		s.d.Favorites = map[string][]Favorite{}
	}
	if s.d.History == nil {
		s.d.History = map[string]map[string]*HistoryItem{}
	}
	if s.d.AdStats == nil {
		s.d.AdStats = map[string]*AdStat{}
	}
	if s.d.TopicViews == nil {
		s.d.TopicViews = map[string]int{}
	}
	if s.d.Notes == nil {
		s.d.Notes = map[string]map[string]*Note{}
	}
	if s.d.Mastery == nil {
		s.d.Mastery = map[string]map[string][]int{}
	}
	if s.d.WrongBook == nil {
		s.d.WrongBook = map[string]map[string]*WrongEntry{}
	}
	if s.d.Activity == nil {
		s.d.Activity = map[string]map[string]int{}
	}
	if s.d.Daily == nil {
		s.d.Daily = map[string]*DayStat{}
	}
	if s.d.Overlay == nil {
		s.d.Overlay = &ContentOverlay{}
	}
	s.d.Overlay.init()
	if s.d.Settings == nil {
		s.d.Settings = defaultSettings()
	}
	normalizeSettings(s.d.Settings)
	for _, ad := range base.Ads {
		if _, ok := s.d.AdStats[ad.ID]; !ok {
			s.d.AdStats[ad.ID] = &AdStat{ID: ad.ID}
		}
	}
}

// loadAll 从 docs 表加载全部数据到内存（注意：内存缓存 + 单实例，写入都在本进程内）。
func (s *Store) loadAll() error {
	rows, err := s.db.Query(`SELECT coll, id, sub, ref, seq, doc FROM docs ORDER BY coll, seq, id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var coll, id, sub, ref, raw string
		var seq int64
		if err := rows.Scan(&coll, &id, &sub, &ref, &seq, &raw); err != nil {
			return err
		}
		if seq > s.seq {
			s.seq = seq
		}
		decode := func(v any) bool {
			if err := json.Unmarshal([]byte(raw), v); err != nil {
				log.Printf("notice: 跳过损坏的记录 %s/%s/%s: %v", coll, id, sub, err)
				return false
			}
			return true
		}
		switch coll {
		case "users":
			u := &User{}
			if decode(u) && u.ID != "" {
				s.d.Users[u.ID] = u
			}
		case "sessions":
			ss := &Session{}
			if decode(ss) {
				s.d.Sessions[id] = ss
			}
		case "favorites":
			var f Favorite
			if decode(&f) {
				s.d.Favorites[id] = append(s.d.Favorites[id], f)
			}
		case "history":
			var h HistoryItem
			if decode(&h) {
				m := s.d.History[id]
				if m == nil {
					m = map[string]*HistoryItem{}
					s.d.History[id] = m
				}
				m[sub] = &h
			}
		case "comments":
			c := &Comment{}
			if decode(c) && c.ID != "" {
				s.d.Comments = append(s.d.Comments, c)
			}
		case "quiz":
			var a QuizAttempt
			if decode(&a) {
				s.d.QuizAttempts = append(s.d.QuizAttempts, a)
			}
		case "downloads":
			var d Download
			if decode(&d) {
				s.d.Downloads = append(s.d.Downloads, d)
			}
		case "adStats":
			st := &AdStat{}
			if decode(st) {
				s.d.AdStats[id] = st
			}
		case "topicViews":
			var n int
			if decode(&n) {
				s.d.TopicViews[id] = n
			}
		case "notes":
			n := &Note{}
			if decode(n) {
				m := s.d.Notes[id]
				if m == nil {
					m = map[string]*Note{}
					s.d.Notes[id] = m
				}
				m[sub] = n
			}
		case "mastery":
			var ids []int
			if decode(&ids) {
				m := s.d.Mastery[id]
				if m == nil {
					m = map[string][]int{}
					s.d.Mastery[id] = m
				}
				m[sub] = ids
			}
		case "wrong":
			e := &WrongEntry{}
			if decode(e) {
				m := s.d.WrongBook[id]
				if m == nil {
					m = map[string]*WrongEntry{}
					s.d.WrongBook[id] = m
				}
				m[sub] = e
			}
		case "pomo":
			p := &PomoSession{}
			if decode(p) {
				s.d.Pomo = append(s.d.Pomo, p)
			}
		case "activity":
			var n int
			if decode(&n) {
				m := s.d.Activity[id]
				if m == nil {
					m = map[string]int{}
					s.d.Activity[id] = m
				}
				m[sub] = n
			}
		case "daily":
			st := &DayStat{}
			if decode(st) {
				s.d.Daily[id] = st
			}
		case "messages":
			m := &Message{}
			if decode(m) {
				s.d.Messages = append(s.d.Messages, m)
			}
		case "feedback":
			f := &Feedback{}
			if decode(f) {
				s.d.Feedback = append(s.d.Feedback, f)
			}
		case "reports":
			r := &Report{}
			if decode(r) {
				s.d.Reports = append(s.d.Reports, r)
			}
		case "audit":
			a := &AuditEntry{}
			if decode(a) {
				s.d.AuditLog = append(s.d.AuditLog, a)
			}
		case "loginLog":
			l := &LoginEntry{}
			if decode(l) {
				s.d.LoginLog = append(s.d.LoginLog, l)
			}
		case "meta":
			switch id {
			case "settings":
				st := &SiteSettings{}
				if decode(st) {
					s.d.Settings = st
				}
			case "overlay":
				o := &ContentOverlay{}
				if decode(o) {
					s.d.Overlay = o
				}
			}
		}
	}
	return rows.Err()
}

// migrateLegacyJSON 在数据库为空时导入旧版 store.json，成功后把旧文件改名保留。
func (s *Store) migrateLegacyJSON(base *Content) (bool, error) {
	raw, err := os.ReadFile(s.jsonPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if err := json.Unmarshal(raw, &s.d); err != nil {
		return false, fmt.Errorf("parse legacy %s: %w", s.jsonPath, err)
	}
	s.fillDefaults(base)
	s.migrate(base)
	if err := s.persistAll(); err != nil {
		return false, err
	}
	backup := s.jsonPath + ".migrated-" + time.Now().Format("20060102-150405")
	if err := os.Rename(s.jsonPath, backup); err != nil {
		log.Printf("notice: 旧数据已导入，但重命名 %s 失败: %v", s.jsonPath, err)
	} else {
		log.Printf("notice: 已将旧版数据 %s 迁移到 SQLite（%s），旧文件保留为备份", s.jsonPath, s.path)
	}
	return true, nil
}

// allRows 把内存数据展开成全部记录行（用于首次建库 / 迁移 / 整库重写）。
func (s *Store) allRows() []docRow {
	rows := make([]docRow, 0, 1024)
	add := func(coll, id, sub, ref string, v any) {
		rows = append(rows, docRow{coll: coll, id: id, sub: sub, ref: ref, doc: v})
	}
	for id, u := range s.d.Users {
		add("users", id, "", id, u)
	}
	for tok, ss := range s.d.Sessions {
		add("sessions", tok, "", ss.UserID, ss)
	}
	for uid, list := range s.d.Favorites {
		for _, f := range list {
			add("favorites", uid, f.TopicID, uid, f)
		}
	}
	for uid, m := range s.d.History {
		for tid, h := range m {
			add("history", uid, tid, uid, h)
		}
	}
	for _, c := range s.d.Comments {
		add("comments", c.ID, "", c.UserID, c)
	}
	for _, a := range s.d.QuizAttempts {
		add("quiz", a.ID, "", a.UserID, a)
	}
	for _, d := range s.d.Downloads {
		add("downloads", d.ID, "", d.UserID, d)
	}
	for id, st := range s.d.AdStats {
		add("adStats", id, "", "", st)
	}
	for tid, n := range s.d.TopicViews {
		add("topicViews", tid, "", "", n)
	}
	for uid, m := range s.d.Notes {
		for tid, n := range m {
			add("notes", uid, tid, uid, n)
		}
	}
	for uid, m := range s.d.Mastery {
		for tid, ids := range m {
			add("mastery", uid, tid, uid, ids)
		}
	}
	for uid, m := range s.d.WrongBook {
		for tid, e := range m {
			add("wrong", uid, tid, uid, e)
		}
	}
	for _, p := range s.d.Pomo {
		add("pomo", p.ID, "", p.UserID, p)
	}
	for uid, m := range s.d.Activity {
		for day, n := range m {
			add("activity", uid, day, uid, n)
		}
	}
	for day, st := range s.d.Daily {
		add("daily", day, "", "", st)
	}
	for _, m := range s.d.Messages {
		add("messages", m.ID, "", m.UserID, m)
	}
	for _, f := range s.d.Feedback {
		add("feedback", f.ID, "", "", f)
	}
	for _, r := range s.d.Reports {
		add("reports", r.ID, "", "", r)
	}
	for _, a := range s.d.AuditLog {
		add("audit", a.ID, "", "", a)
	}
	for _, l := range s.d.LoginLog {
		add("loginLog", loginRowID(l), "", "", l)
	}
	if s.d.Settings != nil {
		add("meta", "settings", "", "", s.d.Settings)
	}
	if s.d.Overlay != nil {
		add("meta", "overlay", "", "", s.d.Overlay)
	}
	return rows
}

// persistAll 在一个事务里整库重写（仅用于首次建库 / 旧数据迁移 / migrate 修正）。
func (s *Store) persistAll() error {
	rows := s.allRows()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM docs`); err != nil {
		tx.Rollback()
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO docs(coll, id, sub, ref, seq, doc) VALUES(?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()
	for _, r := range rows {
		raw, err := json.Marshal(r.doc)
		if err != nil {
			continue
		}
		if _, err := stmt.Exec(r.coll, r.id, r.sub, r.ref, s.nextSeq(), string(raw)); err != nil {
			tx.Rollback()
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (s *Store) nextSeq() int64 {
	n := time.Now().UnixNano()
	if n <= s.seq {
		n = s.seq + 1
	}
	s.seq = n
	return n
}

// putRow 写入/更新一条记录。调用方需持有 s.mu。
func (s *Store) putRow(coll, id, sub, ref string, v any) {
	s.putRows([]docRow{{coll: coll, id: id, sub: sub, ref: ref, doc: v}})
}

// putRows 在一个事务里写入多条记录（更新已存在的行时保留原来的 seq 顺序）。
func (s *Store) putRows(rows []docRow) {
	if s.db == nil || len(rows) == 0 {
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		log.Printf("notice: sqlite begin: %v", err)
		return
	}
	stmt, err := tx.Prepare(`INSERT INTO docs(coll, id, sub, ref, seq, doc) VALUES(?, ?, ?, ?, ?, ?)
		ON CONFLICT(coll, id, sub) DO UPDATE SET doc = excluded.doc, ref = excluded.ref`)
	if err != nil {
		tx.Rollback()
		log.Printf("notice: sqlite prepare: %v", err)
		return
	}
	defer stmt.Close()
	for _, r := range rows {
		raw, err := json.Marshal(r.doc)
		if err != nil {
			log.Printf("notice: 序列化 %s/%s 失败: %v", r.coll, r.id, err)
			continue
		}
		if _, err := stmt.Exec(r.coll, r.id, r.sub, r.ref, s.nextSeq(), string(raw)); err != nil {
			tx.Rollback()
			log.Printf("notice: sqlite 写入 %s/%s 失败: %v", r.coll, r.id, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		log.Printf("notice: sqlite commit: %v", err)
	}
}

// delRow 删除一条记录。调用方需持有 s.mu。
func (s *Store) delRow(coll, id, sub string) {
	if s.db == nil {
		return
	}
	if _, err := s.db.Exec(`DELETE FROM docs WHERE coll = ? AND id = ? AND sub = ?`, coll, id, sub); err != nil {
		log.Printf("notice: sqlite 删除 %s/%s 失败: %v", coll, id, err)
	}
}

// delRows 批量删除记录（一个事务）。
func (s *Store) delRows(keys []docKey) {
	if s.db == nil || len(keys) == 0 {
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		return
	}
	stmt, err := tx.Prepare(`DELETE FROM docs WHERE coll = ? AND id = ? AND sub = ?`)
	if err != nil {
		tx.Rollback()
		return
	}
	defer stmt.Close()
	for _, k := range keys {
		_, _ = stmt.Exec(k.coll, k.id, k.sub)
	}
	_ = tx.Commit()
}

type docKey struct{ coll, id, sub string }

// deleteRowsWhere 执行一条带参数的删除语句（用于按用户 / 按主题批量清理）。
func (s *Store) deleteRowsWhere(query string, args ...any) {
	if s.db == nil {
		return
	}
	if _, err := s.db.Exec(query, args...); err != nil {
		log.Printf("notice: sqlite 批量删除失败: %v", err)
	}
}

// deleteUserRows 删除某个用户的全部个人数据（用户行、会话、收藏、历史、笔记、掌握、错题、活动、答题、下载、番茄、私信）。
// 评论与反馈是否保留由调用方先做匿名化处理（匿名化后 ref 会被清空，这里不会误删）。
func (s *Store) deleteUserRows(userID string) {
	s.deleteRowsWhere(`DELETE FROM docs WHERE ref = ?`, userID)
	s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'activity' AND id = ?`, userID)
}

// trimLogRows 删除被裁剪掉的历史日志行。
func (s *Store) trimLogRows(coll string, removed []string) {
	if len(removed) == 0 {
		return
	}
	keys := make([]docKey, 0, len(removed))
	for _, id := range removed {
		keys = append(keys, docKey{coll: coll, id: id})
	}
	s.delRows(keys)
}

// loginRowID 给登录日志生成稳定的行 key（登录记录本身没有 ID）。
func loginRowID(l *LoginEntry) string {
	return l.Time.Format("20060102150405.000000000") + "|" + l.Username + "|" + l.IP + "|" + l.Reason
}

// ---- 各集合的单行写入快捷方法（调用方都持有 s.mu） ----

func (s *Store) putUser(u *User) { s.putRow("users", u.ID, "", u.ID, u) }

func (s *Store) putSession(tok string, ss *Session) { s.putRow("sessions", tok, "", ss.UserID, ss) }

func (s *Store) putComment(c *Comment) { s.putRow("comments", c.ID, "", c.UserID, c) }

func (s *Store) putMessage(m *Message) { s.putRow("messages", m.ID, "", m.UserID, m) }

func (s *Store) putDay(day string) {
	if st := s.d.Daily[day]; st != nil {
		s.putRow("daily", day, "", "", st)
	}
}

func (s *Store) putActivity(userID, day string) {
	if m := s.d.Activity[userID]; m != nil {
		s.putRow("activity", userID, day, userID, m[day])
	}
}

func (s *Store) putFavorite(userID string, f Favorite) {
	s.putRow("favorites", userID, f.TopicID, userID, f)
}

func (s *Store) putHistory(userID, topicID string, h *HistoryItem) {
	s.putRow("history", userID, topicID, userID, h)
}

func (s *Store) putNote(userID, topicID string, n *Note) {
	s.putRow("notes", userID, topicID, userID, n)
}

func (s *Store) putMastery(userID, topicID string, ids []int) {
	s.putRow("mastery", userID, topicID, userID, ids)
}

func (s *Store) putWrong(userID, quizID string, e *WrongEntry) {
	s.putRow("wrong", userID, quizID, userID, e)
}

func (s *Store) putAttempt(a QuizAttempt) { s.putRow("quiz", a.ID, "", a.UserID, a) }

func (s *Store) putDownload(d Download) { s.putRow("downloads", d.ID, "", d.UserID, d) }

func (s *Store) putPomo(p *PomoSession) { s.putRow("pomo", p.ID, "", p.UserID, p) }

func (s *Store) putAdStat(st *AdStat) { s.putRow("adStats", st.ID, "", "", st) }

func (s *Store) putTopicView(topicID string, n int) { s.putRow("topicViews", topicID, "", "", n) }

func (s *Store) putFeedback(f *Feedback) { s.putRow("feedback", f.ID, "", "", f) }

func (s *Store) putReport(r *Report) { s.putRow("reports", r.ID, "", "", r) }

func (s *Store) putAudit(a *AuditEntry) { s.putRow("audit", a.ID, "", "", a) }

func (s *Store) putLogin(l *LoginEntry) { s.putRow("loginLog", loginRowID(l), "", "", l) }
