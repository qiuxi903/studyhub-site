package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// 本文件：认证（注册 / 登录 / 会话）、个人资料、学习画像、云端设置、数据导出与注销。

type authRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

func validUsername(name string) bool {
	l := utf8.RuneCountInString(name)
	return l >= 3 && l <= 20 && !strings.ContainsAny(name, " \t\n/\\@")
}

// newSession 为用户创建会话并下发 Cookie；Android 客户端的会话永久有效。
func (s *Server) newSession(w http.ResponseWriter, r *http.Request, userID string) (string, string, error) {
	kind := "web"
	if isAppRequest(r) {
		kind = "app"
	}
	tok, err := s.store.CreateSession(userID, kind, clientIP(r), shortUA(r.UserAgent()))
	if err != nil {
		return "", kind, err
	}
	http.SetCookie(w, sessionCookie(tok, kind))
	return tok, kind, nil
}

func sessionInfo(kind string) map[string]any {
	if kind == "app" {
		return map[string]any{"kind": kind, "permanent": true}
	}
	return map[string]any{"kind": kind, "expiresInDays": 30}
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	st := s.store.SettingsSnapshot()
	if !st.RegistrationOpen {
		msg := "站点暂未开放注册"
		if st.RegisterNotice != "" {
			msg = st.RegisterNotice
		}
		writeErr(w, http.StatusForbidden, "registration_closed", msg)
		return
	}
	ip := clientIP(r)
	if !s.limit(r, "reg", 5, 60, time.Hour) {
		writeErr(w, http.StatusTooManyRequests, "too_many", "注册过于频繁，请稍后再试")
		return
	}
	var req authRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Nickname = strings.TrimSpace(req.Nickname)
	if !validUsername(req.Username) {
		writeErr(w, http.StatusBadRequest, "invalid_username", "用户名长度需在 3~20 个字符之间，且不能包含空格、斜杠或 @")
		return
	}
	if utf8.RuneCountInString(req.Password) < 6 {
		writeErr(w, http.StatusBadRequest, "invalid_password", "密码至少 6 位")
		return
	}
	if utf8.RuneCountInString(req.Nickname) > 20 {
		writeErr(w, http.StatusBadRequest, "invalid_nickname", "昵称不能超过 20 个字符")
		return
	}
	u, becameAdmin, err := s.store.CreateUser(req.Username, req.Password, req.Nickname, ip, shortUA(r.UserAgent()))
	if err != nil {
		if errors.Is(err, ErrUserExists) {
			writeErr(w, http.StatusConflict, "user_exists", err.Error())
			return
		}
		writeErr(w, http.StatusInternalServerError, "server_error", "注册失败，请稍后重试")
		return
	}
	s.store.loginLog(u.ID, u.Username, true, ip, r.UserAgent(), "register")
	tok, kind, err := s.newSession(w, r, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "创建会话失败")
		return
	}
	resp := map[string]any{"user": publicUser(u), "token": tok, "session": sessionInfo(kind)}
	if becameAdmin {
		resp["becameAdmin"] = true
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if n, shared := s.limitCount(r, "loginfail"); n >= loginFailLimit(shared) {
		writeErr(w, http.StatusTooManyRequests, "too_many", "登录失败次数过多，请 10 分钟后再试")
		return
	}
	var req authRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	u, err := s.store.Authenticate(req.Username, req.Password)
	if err != nil {
		var banned *BannedError
		if errors.As(err, &banned) {
			s.store.loginLog("", req.Username, false, ip, r.UserAgent(), "banned")
			writeJSON(w, http.StatusForbidden, map[string]any{
				"error": banned.Error(), "code": "banned", "reason": banned.Reason,
				"until": banned.Until, "permanent": banned.Until.IsZero(),
			})
			return
		}
		s.limit(r, "loginfail", loginFailLimit(false), loginFailLimit(true), 10*time.Minute)
		s.store.loginLog("", req.Username, false, ip, r.UserAgent(), "bad_credentials")
		writeErr(w, http.StatusUnauthorized, "bad_credentials", ErrBadCreds.Error())
		return
	}
	tok, kind, err := s.newSession(w, r, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "创建会话失败")
		return
	}
	s.store.loginLog(u.ID, u.Username, true, ip, r.UserAgent(), "login")
	writeJSON(w, http.StatusOK, map[string]any{"user": publicUser(u), "token": tok, "session": sessionInfo(kind)})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	// 请求可能同时带着 Bearer token 与 Cookie 会话：两个都清掉
	for _, tok := range requestTokens(r) {
		s.store.DeleteSession(tok)
	}
	clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	user, tok, kind, renewed, stale := s.authUser(r)
	if user != nil && renewed {
		http.SetCookie(w, sessionCookie(tok, kind))
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user, "staleToken": stale})
}

// POST /api/me/vip/free —— 一键领取永久 VIP（站点「全部免费」开放时可用；不再提供卡密）
func (s *Server) handleFreeVIP(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	if st := s.store.SettingsSnapshot(); !st.VipFreeEnabled {
		writeErr(w, http.StatusForbidden, "vip_disabled", "VIP 领取暂未开放")
		return
	}
	u, err := s.store.SetVIP(user.ID, 0)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "开通失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": u})
}

// ---- 个人资料 / 学习画像 ----

var (
	hexColorRe    = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	allowedAvatar = map[string]bool{
		"user": true, "book": true, "bulb": true, "star": true, "shield": true,
		"fire": true, "atom": true, "dna": true, "target": true, "vip": true,
		"timer": true, "sigma": true, "globe": true, "scale": true,
	}
	allowedGrades = map[string]bool{
		"": true, "初三": true, "高一": true, "高二": true, "高三": true, "大学": true, "其他": true,
	}
)

// validSubjects 过滤出存在的学科 ID 并去重。
func (s *Server) validSubjects(list []string) []string {
	c := s.ct()
	out := []string{}
	seen := map[string]bool{}
	for _, id := range list {
		if _, ok := c.SubjectByID[id]; !ok || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

type profileRequest struct {
	Nickname    string   `json:"nickname"`
	Bio         string   `json:"bio"`
	AvatarColor string   `json:"avatarColor"`
	AvatarIcon  string   `json:"avatarIcon"`
	Grade       string   `json:"grade"`
	Learning    []string `json:"learning"`
	Goals       []string `json:"goals"`
}

func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var req profileRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	req.Nickname = strings.TrimSpace(req.Nickname)
	req.Bio = strings.TrimSpace(req.Bio)
	req.AvatarColor = strings.ToLower(strings.TrimSpace(req.AvatarColor))
	req.AvatarIcon = strings.TrimSpace(req.AvatarIcon)
	req.Grade = strings.TrimSpace(req.Grade)
	if l := utf8.RuneCountInString(req.Nickname); l < 1 || l > 20 {
		writeErr(w, http.StatusBadRequest, "invalid_nickname", "昵称需为 1~20 个字符")
		return
	}
	if utf8.RuneCountInString(req.Bio) > 80 {
		writeErr(w, http.StatusBadRequest, "invalid_bio", "个性签名不能超过 80 个字符")
		return
	}
	if !hexColorRe.MatchString(req.AvatarColor) {
		writeErr(w, http.StatusBadRequest, "invalid_avatar_color", "头像颜色格式不正确")
		return
	}
	if !allowedAvatar[req.AvatarIcon] {
		writeErr(w, http.StatusBadRequest, "invalid_avatar_icon", "头像图标不在可选范围内")
		return
	}
	if !allowedGrades[req.Grade] {
		writeErr(w, http.StatusBadRequest, "invalid_grade", "年级选项不正确")
		return
	}
	if len(req.Learning) > 10 || len(req.Goals) > 10 {
		writeErr(w, http.StatusBadRequest, "invalid_subjects", "选择的学科过多")
		return
	}
	learning, goals := s.validSubjects(req.Learning), s.validSubjects(req.Goals)
	p, err := s.store.UpdateProfile(user.ID, ProfileInput{
		Nickname: &req.Nickname, Bio: &req.Bio, AvatarColor: &req.AvatarColor, AvatarIcon: &req.AvatarIcon,
		Grade: &req.Grade, Learning: learning, Goals: goals,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败，请稍后重试")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": p})
}

type passwordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var req passwordRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if req.OldPassword == "" {
		writeErr(w, http.StatusBadRequest, "invalid_password", "请输入原密码")
		return
	}
	if l := utf8.RuneCountInString(req.NewPassword); l < 6 || l > 64 {
		writeErr(w, http.StatusBadRequest, "invalid_password", "新密码长度需在 6~64 位之间")
		return
	}
	if req.NewPassword == req.OldPassword {
		writeErr(w, http.StatusBadRequest, "invalid_password", "新密码不能与原密码相同")
		return
	}
	if err := s.store.ChangePassword(user.ID, req.OldPassword, req.NewPassword); err != nil {
		if errors.Is(err, ErrWrongPassword) {
			writeErr(w, http.StatusBadRequest, "wrong_password", ErrWrongPassword.Error())
			return
		}
		writeErr(w, http.StatusInternalServerError, "server_error", "修改密码失败，请稍后重试")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleOnboarding 完成注册后的引导：年级 / 在学学科 / 想学学科。
func (s *Server) handleOnboarding(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var req profileRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	req.Grade = strings.TrimSpace(req.Grade)
	if !allowedGrades[req.Grade] {
		writeErr(w, http.StatusBadRequest, "invalid_grade", "年级选项不正确")
		return
	}
	p, err := s.store.SetOnboarding(user.ID, req.Grade, s.validSubjects(req.Learning), s.validSubjects(req.Goals))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败，请稍后重试")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": p})
}

// ---- 云端设置 ----

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	settings, saved := s.store.UserSettings(user.ID)
	writeJSON(w, http.StatusOK, map[string]any{"settings": settings, "saved": saved})
}

func (s *Server) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var in UserSettings
	if err := decodeBody(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	in.normalize()
	if err := s.store.SaveUserSettings(user.ID, in); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败，请稍后重试")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": in})
}

// handleExport 导出我的全部数据（JSON）。
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	data := s.store.ExportData(user.ID)
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "导出失败")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"studyhub-my-data-%s.json\"", user.Username))
	_, _ = w.Write(raw)
}

type deleteAccountRequest struct {
	Password string `json:"password"`
}

// handleDeleteAccount 注销账号：校验密码后删除个人数据，评论匿名化保留。
func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	user := s.requireUser(w, r)
	if user == nil {
		return
	}
	var req deleteAccountRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if _, err := s.store.Authenticate(user.Username, req.Password); err != nil {
		writeErr(w, http.StatusBadRequest, "wrong_password", "密码不正确")
		return
	}
	if user.Role == RoleAdmin && !s.store.HasOtherAdmin(user.ID) {
		writeErr(w, http.StatusBadRequest, "last_admin", "你是唯一的管理员，请先指定其他管理员后再注销")
		return
	}
	if err := s.store.DeleteUser(user.ID, false); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "注销失败，请稍后重试")
		return
	}
	clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
