package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// 本文件：评论区接口 —— 列表 / 回复 / 发表 / 修改 / 删除 / 点赞 / 举报。

func (s *Server) handleComments(w http.ResponseWriter, r *http.Request) {
	c := s.ct()
	topicID := r.PathValue("id")
	if _, ok := c.TopicByID[topicID]; !ok {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	user := s.currentUser(w, r)
	isAdmin := user != nil && user.Role == RoleAdmin
	sortKey := r.URL.Query().Get("sort")
	if sortKey != "new" {
		sortKey = "hot"
	}
	page, size := pageArgs(r, 20, 50)
	items, total, hasMore := s.store.ListComments(topicID, userIDOf(user), isAdmin, sortKey, page, size)
	writeJSON(w, http.StatusOK, map[string]any{"comments": items, "total": total, "page": page, "hasMore": hasMore, "sort": sortKey})
}

func userIDOf(u *PublicUser) string {
	if u == nil {
		return ""
	}
	return u.ID
}

func (s *Server) handleReplies(w http.ResponseWriter, r *http.Request) {
	user := s.currentUser(w, r)
	isAdmin := user != nil && user.Role == RoleAdmin
	page, size := pageArgs(r, 20, 100)
	replies, total, hasMore, root := s.store.ListReplies(r.PathValue("id"), userIDOf(user), isAdmin, page, size)
	if root == nil {
		writeErr(w, http.StatusNotFound, "not_found", "评论不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"replies": replies, "total": total, "page": page, "hasMore": hasMore, "root": root})
}

type commentRequest struct {
	Content  string `json:"content"`
	ParentID string `json:"parentId"`
}

// checkComment 校验评论内容：长度、敏感词、发言冷却。
func (s *Server) checkComment(w http.ResponseWriter, user *PublicUser, content string) bool {
	if n := len([]rune(content)); n < 1 || n > 500 {
		writeErr(w, http.StatusBadRequest, "invalid_content", "评论内容需在 1~500 字之间")
		return false
	}
	st := s.store.SettingsSnapshot()
	for _, word := range st.SensitiveWords {
		if word != "" && strings.Contains(content, word) {
			writeErr(w, http.StatusBadRequest, "sensitive", "评论包含不允许使用的词语，请修改后再发")
			return false
		}
	}
	if st.CommentCooldown > 0 && user != nil {
		s.talkMu.Lock()
		lastAt := s.lastComment[user.ID]
		wait := time.Duration(st.CommentCooldown)*time.Second - time.Since(lastAt)
		if wait > 0 && !lastAt.IsZero() {
			s.talkMu.Unlock()
			writeErr(w, http.StatusTooManyRequests, "cooldown", "发言太快啦，请 "+strconv.Itoa(int(wait.Seconds())+1)+" 秒后再试")
			return false
		}
		s.lastComment[user.ID] = time.Now()
		s.talkMu.Unlock()
	}
	return true
}

func (s *Server) handleAddComment(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	topicID := r.PathValue("id")
	if _, ok := s.ct().TopicByID[topicID]; !ok {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	var req commentRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	content := strings.TrimSpace(req.Content)
	if !s.checkComment(w, user, content) {
		return
	}
	pending := s.store.SettingsSnapshot().CommentReview
	c, err := s.store.AddComment(topicID, user, content, strings.TrimSpace(req.ParentID), pending)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_parent", "回复的评论不存在或不可回复")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"comment": c, "pending": c.Status == "pending"})
}

func (s *Server) handleEditComment(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var req commentRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	content := strings.TrimSpace(req.Content)
	if !s.checkComment(w, user, content) {
		return
	}
	c, err := s.store.UpdateComment(r.PathValue("id"), user.ID, content)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "评论不存在或无权修改")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comment": c})
}

func (s *Server) handleDeleteComment(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	if err := s.store.DeleteComment(r.PathValue("id"), user.ID, user.Role == RoleAdmin); err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "评论不存在或无权删除")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleLikeComment(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	likes, liked, err := s.store.ToggleCommentLike(r.PathValue("id"), user)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "评论不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "likes": likes, "liked": liked})
}

type reportRequest struct {
	Reason string `json:"reason"`
	Detail string `json:"detail"`
}

var reportReasons = map[string]bool{
	"垃圾广告": true, "人身攻击": true, "违法违规": true, "泄露答案": true, "其他": true,
}

func (s *Server) handleReportComment(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var req reportRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if !reportReasons[req.Reason] {
		writeErr(w, http.StatusBadRequest, "invalid_reason", "请选择举报原因")
		return
	}
	id := r.PathValue("id")
	if s.store.FindComment(id) == nil {
		writeErr(w, http.StatusNotFound, "not_found", "评论不存在")
		return
	}
	s.talkMu.Lock()
	if time.Now().After(s.reportReset) {
		s.reportCount = map[string]int{}
		s.reportReset = time.Now().Add(time.Hour)
	}
	if s.reportCount[user.ID] >= 20 {
		s.talkMu.Unlock()
		writeErr(w, http.StatusTooManyRequests, "too_many", "举报太频繁，请稍后再试")
		return
	}
	s.reportCount[user.ID]++
	s.talkMu.Unlock()
	if s.store.HasReport(user.ID, id) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "dup": true})
		return
	}
	s.store.AddReport("comment", id, user, req.Reason, clip(strings.TrimSpace(req.Detail), 200))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
