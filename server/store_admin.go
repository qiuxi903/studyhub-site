package main

import (
	"sort"
	"strings"
	"time"
)

// 本文件：管理后台用到的用户查询、用户详情、管理员备注。

// UserFilter 是后台用户列表的筛选条件。
type UserFilter struct {
	Q, Role, Status, VIP, Grade, Sort string
	Page, Size                        int
}

// UserRow 是后台用户列表/详情里的单个用户（公开资料 + 管理字段 + 学习统计）。
type UserRow struct {
	PublicUser
	Banned      bool      `json:"banned"`
	BanReason   string    `json:"banReason,omitempty"`
	BannedUntil time.Time `json:"bannedUntil,omitzero"`
	LastSeenAt  time.Time `json:"lastSeenAt,omitzero"`
	LastIP      string    `json:"lastIp,omitempty"`
	LastUA      string    `json:"lastUa,omitempty"`
	AdminNote   string    `json:"adminNote,omitempty"`
	Stats       userStats `json:"stats"`
}

func (s *Store) rowLocked(u *User, st map[string]*userStats) UserRow {
	row := UserRow{PublicUser: publicUser(u)}
	row.Banned = s.isBannedLocked(u)
	row.BanReason = u.BanReason
	row.BannedUntil = u.BannedUntil // 零值 = 永久封禁
	row.LastSeenAt = u.LastSeenAt
	row.LastIP = u.LastIP
	row.LastUA = u.LastUA
	row.AdminNote = u.AdminNote
	if x, ok := st[u.ID]; ok {
		row.Stats = *x
	}
	return row
}

// AdminUsers 按条件分页查询用户。
func (s *Store) AdminUsers(f UserFilter) ([]UserRow, int, map[string]int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Size < 1 || f.Size > 200 {
		f.Size = 20
	}
	stats := s.allStatsLocked()
	now := time.Now()
	q := strings.ToLower(strings.TrimSpace(f.Q))
	all := []UserRow{}
	facets := map[string]int{"admins": 0, "banned": 0, "vipActive": 0}
	for _, u := range s.d.Users {
		row := s.rowLocked(u, stats)
		if u.Role == RoleAdmin {
			facets["admins"]++
		}
		if row.Banned {
			facets["banned"]++
		}
		if row.VIPActive {
			facets["vipActive"]++
		}
		if q != "" && !strings.Contains(strings.ToLower(u.Username+" "+u.Nickname+" "+u.ID+" "+u.Bio), q) {
			continue
		}
		switch f.Role {
		case "admin":
			if u.Role != RoleAdmin {
				continue
			}
		case "user":
			if u.Role == RoleAdmin {
				continue
			}
		}
		switch f.Status {
		case "banned":
			if !row.Banned {
				continue
			}
		case "normal":
			if row.Banned {
				continue
			}
		}
		switch f.VIP {
		case "active":
			if !row.VIPActive {
				continue
			}
		case "expired":
			if !u.VIP || now.Before(u.VIPExpire) {
				continue
			}
		case "none":
			if u.VIP {
				continue
			}
		}
		if f.Grade != "" {
			want := f.Grade
			if want == "none" {
				want = ""
			}
			if u.Grade != want {
				continue
			}
		}
		all = append(all, row)
	}
	sort.SliceStable(all, func(i, j int) bool {
		switch f.Sort {
		case "lastseen":
			return all[i].LastSeenAt.After(all[j].LastSeenAt)
		case "focus":
			return all[i].Stats.FocusMinutes > all[j].Stats.FocusMinutes
		case "comments":
			return all[i].Stats.Comments > all[j].Stats.Comments
		case "name":
			return all[i].Nickname < all[j].Nickname
		case "old":
			return all[i].CreatedAt.Before(all[j].CreatedAt)
		}
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	items, total := paginate(all, f.Page, f.Size)
	return items, total, facets
}

// AdminUserDetail 返回后台「用户详情」抽屉需要的全部数据。
func (s *Store) AdminUserDetail(userID, currentToken string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return nil
	}
	row := s.rowLocked(u, s.allStatsLocked())
	now := time.Now()

	// 会话
	sessions := []SessionView{}
	for tok, sess := range s.d.Sessions {
		if sess.UserID == userID {
			sessions = append(sessions, SessionView{
				SID: sid(tok), Kind: sess.Kind, IP: sess.IP, UA: sess.UA,
				CreatedAt: sess.CreatedAt, LastSeen: sess.LastSeen, ExpiresAt: sess.ExpiresAt,
				Permanent: sess.Kind == "app", Current: tok == currentToken,
			})
		}
	}
	sort.Slice(sessions, func(i, j int) bool { return sessions[i].LastSeen.After(sessions[j].LastSeen) })
	// 登录记录
	logins := []LoginEntry{}
	for i := len(s.d.LoginLog) - 1; i >= 0 && len(logins) < 20; i-- {
		if s.d.LoginLog[i].UserID == userID || (s.d.LoginLog[i].UserID == "" && strings.EqualFold(s.d.LoginLog[i].Username, u.Username)) {
			logins = append(logins, *s.d.LoginLog[i])
		}
	}
	// 评论
	comments := []*Comment{}
	for i := len(s.d.Comments) - 1; i >= 0 && len(comments) < 20; i-- {
		if s.d.Comments[i].UserID == userID {
			comments = append(comments, commentView(s.d.Comments[i], userID))
		}
	}
	// 观看历史
	history := []HistoryItem{}
	for _, h := range s.d.History[userID] {
		history = append(history, *h)
	}
	sort.Slice(history, func(i, j int) bool { return history[i].UpdatedAt.After(history[j].UpdatedAt) })
	if len(history) > 12 {
		history = history[:12]
	}
	// 收藏
	favs := append([]Favorite{}, s.d.Favorites[userID]...)
	// 答题记录
	attempts := []QuizAttempt{}
	for i := len(s.d.QuizAttempts) - 1; i >= 0 && len(attempts) < 12; i-- {
		if s.d.QuizAttempts[i].UserID == userID {
			attempts = append(attempts, s.d.QuizAttempts[i])
		}
	}
	// 番茄钟
	pomo := []PomoSession{}
	for i := len(s.d.Pomo) - 1; i >= 0 && len(pomo) < 12; i-- {
		if s.d.Pomo[i].UserID == userID {
			pomo = append(pomo, *s.d.Pomo[i])
		}
	}
	// 最近 30 天活跃
	activity := []map[string]any{}
	for i := 29; i >= 0; i-- {
		day := dayKey(now.AddDate(0, 0, -i))
		activity = append(activity, map[string]any{"date": day, "count": s.d.Activity[userID][day]})
	}
	// 收到的站内信
	messages := []map[string]any{}
	for i := len(s.d.Messages) - 1; i >= 0 && len(messages) < 20; i-- {
		m := s.d.Messages[i]
		if m.UserID == userID {
			messages = append(messages, map[string]any{
				"id": m.ID, "title": m.Title, "type": m.Type, "createdAt": m.CreatedAt, "read": !m.ReadBy[userID].IsZero(),
			})
		}
	}
	// 笔记 / 错题概览
	notes := []map[string]any{}
	for topicID, n := range s.d.Notes[userID] {
		notes = append(notes, map[string]any{"topicId": topicID, "content": clip(n.Content, 120), "updatedAt": n.UpdatedAt})
		if len(notes) >= 12 {
			break
		}
	}
	wrong := len(s.d.WrongBook[userID])
	mastered := 0
	for _, e := range s.d.WrongBook[userID] {
		if e.Mastered {
			mastered++
		}
	}
	return map[string]any{
		"user": row, "sessions": sessions, "logins": logins, "comments": comments,
		"history": history, "favorites": favs, "quizAttempts": attempts, "pomo": pomo,
		"activity": activity, "messages": messages, "notes": notes,
		"wrongbook": map[string]int{"total": wrong, "mastered": mastered},
	}
}

func (s *Store) SetAdminNote(userID, note string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return ErrNotFound
	}
	u.AdminNote = clip(strings.TrimSpace(note), 500)
	s.putUser(u)
	return nil
}

// UserIDs 返回全部用户 ID（批量操作校验用）。
func (s *Store) UserIDs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.d.Users))
	for id := range s.d.Users {
		out = append(out, id)
	}
	return out
}

// SetBannedBatch 批量封禁 / 解封，返回成功条数。
func (s *Store) SetBannedBatch(ids []string, banned bool, days int, reason string) int {
	n := 0
	for _, id := range ids {
		if err := s.SetBan(id, banned, days, reason); err == nil {
			n++
		}
	}
	return n
}

// UsersSnapshot 返回全部用户的只读快照（导出、发全体消息前校验用）。
func (s *Store) UserSnapshot() []PublicUser {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]PublicUser, 0, len(s.d.Users))
	for _, u := range s.d.Users {
		out = append(out, publicUser(u))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

// Counts 返回若干总量（/api/site 的「站点规模」等场景使用）。
func (s *Store) Counts() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return map[string]int{"users": len(s.d.Users), "sessions": len(s.d.Sessions), "comments": len(s.d.Comments)}
}
