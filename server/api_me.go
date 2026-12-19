package main

import (
	"net/http"
	"strings"
	"time"
)

// 本文件：登录用户的数据接口 —— 概览、收藏夹、进度、笔记、要点掌握、错题本、番茄钟、学习报告、站内信。

type favItem struct {
	Topic    Topic     `json:"topic"`
	AddedAt  time.Time `json:"addedAt"`
	Folder   string    `json:"folder"`
	Note     string    `json:"note,omitempty"`
	Position float64   `json:"position"`
	Duration float64   `json:"duration"`
	Percent  int       `json:"percent"`
}

func (s *Server) favoriteItems(c *Content, userID string, favs []Favorite) []favItem {
	hist := map[string]*HistoryItem{}
	for _, h := range s.store.ListHistory(userID) {
		cp := h
		hist[h.TopicID] = &cp
	}
	items := []favItem{}
	for _, f := range favs {
		t, ok := c.TopicByID[f.TopicID]
		if !ok || t.Hidden {
			continue
		}
		it := favItem{Topic: s.topicView(t), AddedAt: f.AddedAt, Folder: f.Folder, Note: f.Note}
		if h := hist[f.TopicID]; h != nil {
			it.Position, it.Duration = h.Position, h.Duration
			if h.Duration > 0 {
				it.Percent = int(h.Position / h.Duration * 100)
				if it.Percent > 100 {
					it.Percent = 100
				}
			}
		}
		items = append(items, it)
	}
	return items
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	c := s.ct()
	favItems := s.favoriteItems(c, user.ID, s.store.ListFavorites(user.ID))
	hist := s.store.ListHistory(user.ID)
	histItems := make([]map[string]any, 0, len(hist))
	for _, h := range hist {
		if t, ok := c.TopicByID[h.TopicID]; ok && !t.Hidden {
			percent := 0.0
			if h.Duration > 0 {
				percent = h.Position / h.Duration * 100
				if percent > 100 {
					percent = 100
				}
			}
			histItems = append(histItems, map[string]any{
				"topic": s.topicView(t), "position": h.Position, "duration": h.Duration,
				"percent": percent, "updatedAt": h.UpdatedAt,
			})
		}
	}
	attempts := s.store.ListQuizAttempts(user.ID)
	dl := s.store.ListDownloads(user.ID)
	dlItems := make([]map[string]any, 0, len(dl))
	for _, d := range dl {
		if doc, ok := c.LibraryByID[d.DocID]; ok && !doc.Hidden {
			dlItems = append(dlItems, map[string]any{"doc": s.libraryView(c, doc, user), "downloadedAt": d.CreatedAt})
		}
	}
	avg := 0
	if len(attempts) > 0 {
		sum := 0
		for _, a := range attempts {
			sum += a.Score
		}
		avg = sum / len(attempts)
	}
	st := s.store.StatsOf(user.ID)
	folders := []string{}
	seen := map[string]bool{}
	for _, it := range favItems {
		if it.Folder != "" && !seen[it.Folder] {
			seen[it.Folder] = true
			folders = append(folders, it.Folder)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user": user, "favorites": favItems, "history": histItems,
		"quizAttempts": attempts, "downloads": dlItems, "folders": folders,
		"stats": map[string]int{
			"favoriteCount": len(favItems), "historyCount": len(histItems),
			"quizCount": len(attempts), "downloadCount": len(dlItems), "avgScore": avg,
			"streak": st.Streak, "focusMinutes": st.FocusMinutes, "wrongbook": st.Wrongbook, "comments": st.Comments,
		},
	})
}

func (s *Server) handleMyStats(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	writeJSON(w, http.StatusOK, s.store.UserReport(user.ID))
}

// ---- 收藏夹 ----

func (s *Server) handleFavorites(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	items := s.favoriteItems(s.ct(), user.ID, s.store.ListFavorites(user.ID))
	folders := []string{}
	seen := map[string]bool{}
	for _, it := range items {
		if it.Folder != "" && !seen[it.Folder] {
			seen[it.Folder] = true
			folders = append(folders, it.Folder)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items), "folders": folders})
}

type favoriteBody struct {
	Folder string `json:"folder"`
}

func (s *Server) handleAddFavorite(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	topicID := r.PathValue("topicId")
	if _, ok := s.ct().TopicByID[topicID]; !ok {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	var body favoriteBody
	_ = decodeBody(r, &body)
	if _, err := s.store.AddFavorite(user.ID, topicID, body.Folder); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "收藏失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "favorited": true, "topicId": topicID})
}

func (s *Server) handleRemoveFavorite(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	topicID := r.PathValue("topicId")
	s.store.RemoveFavorite(user.ID, topicID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "favorited": false, "topicId": topicID})
}

type favoriteUpdate struct {
	Folder *string `json:"folder"`
	Note   *string `json:"note"`
}

// handleUpdateFavorite 修改收藏夹归属或备注。
func (s *Server) handleUpdateFavorite(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var body favoriteUpdate
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	f, err := s.store.UpdateFavorite(user.ID, r.PathValue("topicId"), body.Folder, body.Note)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "收藏不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "favorite": f})
}

type mergeBody struct {
	Items []Favorite `json:"items"`
}

// handleMergeFavorites 登录后把本机的游客收藏并入云端。
func (s *Server) handleMergeFavorites(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var body mergeBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if len(body.Items) > 500 {
		body.Items = body.Items[:500]
	}
	// 只合并仍然存在的知识点，过滤掉已删除 / 伪造的 ID
	c := s.ct()
	valid := make([]Favorite, 0, len(body.Items))
	for _, it := range body.Items {
		if t, ok := c.TopicByID[it.TopicID]; ok && !t.Hidden {
			valid = append(valid, it)
		}
	}
	added, err := s.store.MergeFavorites(user.ID, valid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "合并失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "added": added, "total": len(s.store.ListFavorites(user.ID))})
}

type idsBody struct {
	IDs []string `json:"ids"`
}

func (s *Server) handleRemoveFavorites(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var body idsBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	n := s.store.RemoveFavorites(user.ID, body.IDs)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": n})
}

// ---- 观看进度 ----

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	c := s.ct()
	hist := s.store.ListHistory(user.ID)
	items := make([]map[string]any, 0, len(hist))
	for _, h := range hist {
		if t, ok := c.TopicByID[h.TopicID]; ok && !t.Hidden {
			items = append(items, map[string]any{
				"topic": s.topicView(t), "position": h.Position, "duration": h.Duration, "updatedAt": h.UpdatedAt,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) handleClearHistory(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var body idsBody
	_ = decodeBody(r, &body)
	n := s.store.ClearHistory(user.ID, body.IDs)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": n})
}

type historyRequest struct {
	TopicID  string  `json:"topicId"`
	Position float64 `json:"position"`
	Duration float64 `json:"duration"`
}

func (s *Server) handleSaveHistory(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var req historyRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	t, ok := s.ct().TopicByID[req.TopicID]
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	if req.Position < 0 {
		req.Position = 0
	}
	if req.Duration <= 0 {
		req.Duration = float64(t.Duration)
	}
	item, err := s.store.UpsertHistory(user.ID, req.TopicID, req.Position, req.Duration)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存进度失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "item": item})
}

func (s *Server) handleMyQuizzes(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"attempts": s.store.ListQuizAttempts(user.ID)})
}

func (s *Server) handleMyComments(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	page, size := pageArgs(r, 20, 50)
	c := s.ct()
	items, total := s.store.MyComments(user.ID, page, size)
	for _, it := range items {
		if t, ok := c.TopicByID[it.TopicID]; ok {
			it.TopicName = t.Name
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page, "hasMore": page*size < total})
}

// ---- 笔记 / 要点掌握 ----

type noteRequest struct {
	Content string `json:"content"`
}

// handleMyNotes 我的笔记列表（带知识点信息与掌握数）。
func (s *Server) handleMyNotes(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	c := s.ct()
	items := []map[string]any{}
	for _, n := range s.store.ListNotes(user.ID) {
		t, ok := c.TopicByID[n.TopicID]
		if !ok || t.Hidden {
			continue
		}
		items = append(items, map[string]any{
			"topic": s.topicView(t), "content": n.Content, "updatedAt": n.UpdatedAt,
			"mastered": len(s.store.GetMastery(user.ID, n.TopicID)),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) handleSaveNote(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	topicID := r.PathValue("id")
	if _, ok := s.ct().TopicByID[topicID]; !ok {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	var req noteRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if len([]rune(req.Content)) > 5000 {
		writeErr(w, http.StatusBadRequest, "too_long", "笔记不能超过 5000 字")
		return
	}
	note, err := s.store.SaveNote(user.ID, topicID, req.Content)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "note": note})
}

type masteryRequest struct {
	Indices []int `json:"indices"`
}

func (s *Server) handleSaveMastery(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	topicID := r.PathValue("id")
	if _, ok := s.ct().TopicByID[topicID]; !ok {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	var req masteryRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if err := s.store.SaveMastery(user.ID, topicID, req.Indices); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "indices": s.store.GetMastery(user.ID, topicID)})
}

// ---- 错题本 ----

type wrongItem struct {
	Quiz        Quiz      `json:"quiz"`
	SubjectName string    `json:"subjectName"`
	TopicName   string    `json:"topicName"`
	WrongCount  int       `json:"wrongCount"`
	LastChoice  int       `json:"lastChoice"`
	AddedAt     time.Time `json:"addedAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Mastered    bool      `json:"mastered"`
	MasteredAt  time.Time `json:"masteredAt,omitzero"`
}

func (s *Server) wrongItems(c *Content, userID string) []wrongItem {
	book := s.store.ListWrong(userID)
	items := []wrongItem{}
	for id, e := range book {
		q, ok := c.QuizByID[id]
		if !ok || q.Hidden {
			continue
		}
		it := wrongItem{Quiz: *q, WrongCount: e.WrongCount, LastChoice: e.LastChoice, AddedAt: e.AddedAt, UpdatedAt: e.UpdatedAt, Mastered: e.Mastered, MasteredAt: e.MasteredAt}
		if sub, ok := c.SubjectByID[q.Subject]; ok {
			it.SubjectName = sub.Name
		}
		if t, ok := c.TopicByID[q.Topic]; ok {
			it.TopicName = t.Name
		}
		items = append(items, it)
	}
	sortWrong(items)
	return items
}

func sortWrong(items []wrongItem) {
	// 未掌握在前、错得多的在前，其次最近加入
	for i := 1; i < len(items); i++ {
		for j := i; j > 0; j-- {
			a, b := items[j], items[j-1]
			less := false
			if a.Mastered != b.Mastered {
				less = !a.Mastered
			} else if a.WrongCount != b.WrongCount {
				less = a.WrongCount > b.WrongCount
			} else {
				less = a.UpdatedAt.After(b.UpdatedAt)
			}
			if less {
				items[j], items[j-1] = b, a
			} else {
				break
			}
		}
	}
}

func (s *Server) handleWrongBook(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	items := s.wrongItems(s.ct(), user.ID)
	bySubject := map[string]int{}
	active := 0
	for _, it := range items {
		if it.Mastered {
			continue
		}
		active++
		bySubject[it.Quiz.Subject]++
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items), "active": active, "bySubject": bySubject})
}

func (s *Server) handleWrongAdd(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var body struct {
		idsBody
		Choices map[string]int `json:"choices"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	added := s.store.AddWrong(user.ID, body.IDs, body.Choices)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "added": added})
}

func (s *Server) handleWrongResolve(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var body idsBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	n := s.store.ResolveWrong(user.ID, body.IDs)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "resolved": n})
}

type wrongMergeBody struct {
	Counts map[string]int `json:"counts"`
}

func (s *Server) handleWrongMerge(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var body wrongMergeBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	counts := map[string]int{}
	for id, n := range body.Counts {
		if q, ok := c.QuizByID[id]; ok && !q.Hidden && n > 0 {
			counts[id] = n
		}
	}
	added := s.store.MergeWrong(user.ID, counts)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "added": added})
}

func (s *Server) handleWrongRemove(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var body idsBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	n := s.store.RemoveWrong(user.ID, body.IDs)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": n})
}

// ---- 番茄钟 ----

type pomoRequest struct {
	Minutes   int       `json:"minutes"`
	StartedAt time.Time `json:"startedAt"`
	EndedAt   time.Time `json:"endedAt"`
	Source    string    `json:"source"`
}

func (s *Server) handlePomodoro(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var req pomoRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if req.Minutes < 1 || req.Minutes > 240 {
		writeErr(w, http.StatusBadRequest, "invalid_minutes", "专注时长不合法")
		return
	}
	if req.Source != "app" {
		req.Source = "web"
	}
	p, err := s.store.AddPomo(user.ID, req.Minutes, req.StartedAt, req.EndedAt, req.Source)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "记录失败")
		return
	}
	st := s.store.StatsOf(user.ID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "session": p, "todayFocus": s.store.todayFocus(user.ID), "streak": st.Streak})
}

func (s *Store) todayFocus(userID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	today := dayKey(time.Now())
	n := 0
	for _, p := range s.d.Pomo {
		if p.UserID == userID && dayKey(p.EndedAt) == today {
			n += p.Minutes
		}
	}
	return n
}

// ---- 站内信 ----

func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	page, size := pageArgs(r, 20, 50)
	items, total, unread := s.store.ListMessages(user, page, size)
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "unread": unread, "page": page, "hasMore": page*size < total})
}

func (s *Server) handleUnread(w http.ResponseWriter, r *http.Request) {
	user := s.currentUser(w, r)
	if user == nil {
		writeJSON(w, http.StatusOK, map[string]any{"unread": 0})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unread": s.store.UnreadCount(user.ID)})
}

type readBody struct {
	IDs []string `json:"ids"`
	All bool     `json:"all"`
}

func (s *Server) handleMessagesRead(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var body readBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	ids := body.IDs
	if body.All {
		ids = nil
	}
	n := s.store.MarkRead(user.ID, ids)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "marked": n, "unread": s.store.UnreadCount(user.ID)})
}

// ---- 意见反馈 ----

type feedbackRequest struct {
	Content string `json:"content"`
	Contact string `json:"contact"`
	Page    string `json:"page"`
}

func (s *Server) handleFeedback(w http.ResponseWriter, r *http.Request) {
	if !s.limit(r, "fb", 5, 60, time.Hour) {
		writeErr(w, http.StatusTooManyRequests, "too_many", "提交太频繁，请稍后再试")
		return
	}
	var req feedbackRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if n := len([]rune(req.Content)); n < 5 || n > 2000 {
		writeErr(w, http.StatusBadRequest, "invalid_content", "反馈内容需在 5~2000 字之间")
		return
	}
	req.Contact = clip(strings.TrimSpace(req.Contact), 60)
	req.Page = clip(strings.TrimSpace(req.Page), 100)
	user := s.currentUser(w, r)
	uid, nick := "", "游客"
	if user != nil {
		uid, nick = user.ID, user.Nickname
	}
	f := s.store.AddFeedback(uid, nick, req.Content, req.Contact, req.Page, shortUA(r.UserAgent()))
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "id": f.ID})
}
