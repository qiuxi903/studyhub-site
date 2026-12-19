package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// 本文件：管理后台接口（除内容管理外）。全部需要管理员权限，写操作会记入操作日志。

func (s *Server) adminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/admin/dashboard", s.adminDashboard)
	mux.HandleFunc("GET /api/admin/users", s.adminUsers)
	mux.HandleFunc("GET /api/admin/users/export.csv", s.adminUsersExport)
	mux.HandleFunc("GET /api/admin/users/{id}", s.adminUserDetail)
	mux.HandleFunc("POST /api/admin/users/batch", s.adminUsersBatch)
	mux.HandleFunc("POST /api/admin/users/{id}/role", s.adminUserRole)
	mux.HandleFunc("POST /api/admin/users/{id}/ban", s.adminUserBan)
	mux.HandleFunc("POST /api/admin/users/{id}/password", s.adminUserPassword)
	mux.HandleFunc("POST /api/admin/users/{id}/vip", s.adminUserVip)
	mux.HandleFunc("POST /api/admin/users/{id}/profile", s.adminUserProfile)
	mux.HandleFunc("POST /api/admin/users/{id}/note", s.adminUserNote)
	mux.HandleFunc("POST /api/admin/users/{id}/logout", s.adminUserLogout)
	mux.HandleFunc("DELETE /api/admin/users/{id}", s.adminUserDelete)
	mux.HandleFunc("POST /api/admin/sessions/{sid}", s.adminKickSession)

	mux.HandleFunc("GET /api/admin/comments", s.adminComments)
	mux.HandleFunc("POST /api/admin/comments/{id}/status", s.adminCommentStatus)
	mux.HandleFunc("POST /api/admin/comments/{id}/pin", s.adminCommentPin)
	mux.HandleFunc("DELETE /api/admin/comments/{id}", s.adminCommentDelete)

	mux.HandleFunc("GET /api/admin/announcements", s.adminAnnouncements)
	mux.HandleFunc("POST /api/admin/announcements", s.adminAnnouncementSave)
	mux.HandleFunc("PUT /api/admin/announcements/{id}", s.adminAnnouncementSave)
	mux.HandleFunc("DELETE /api/admin/announcements/{id}", s.adminAnnouncementDelete)

	mux.HandleFunc("GET /api/admin/messages", s.adminMessages)
	mux.HandleFunc("POST /api/admin/messages", s.adminMessageSend)
	mux.HandleFunc("DELETE /api/admin/messages/{id}", s.adminMessageDelete)

	mux.HandleFunc("GET /api/admin/feedback", s.adminFeedback)
	mux.HandleFunc("PUT /api/admin/feedback/{id}", s.adminFeedbackUpdate)
	mux.HandleFunc("DELETE /api/admin/feedback/{id}", s.adminFeedbackDelete)

	mux.HandleFunc("GET /api/admin/reports", s.adminReports)
	mux.HandleFunc("PUT /api/admin/reports/{id}", s.adminReportUpdate)

	mux.HandleFunc("GET /api/admin/settings", s.adminGetSettings)
	mux.HandleFunc("PUT /api/admin/settings", s.adminSaveSettings)
	mux.HandleFunc("GET /api/admin/backup", s.adminBackup)
	mux.HandleFunc("POST /api/admin/reset-stats", s.adminResetStats)
	mux.HandleFunc("GET /api/admin/logs", s.adminLogs)

	s.adminContentRoutes(mux)
}

// distList 把 {名称: 数量} 转成按数量倒序的列表，并把学科 ID 换成名称。
func distList(m map[string]int, c *Content) []map[string]any {
	out := make([]map[string]any, 0, len(m))
	for k, v := range m {
		name := k
		if sub, ok := c.SubjectByID[k]; ok {
			name = sub.Name
		}
		out = append(out, map[string]any{"name": name, "id": k, "count": v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["count"].(int) > out[j]["count"].(int) })
	return out
}

// ---- 概览 ----

func (s *Server) adminDashboard(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	data := s.store.Dashboard(days)
	c := s.ct()
	type commentRow struct {
		*Comment
		TopicName string `json:"topicName"`
	}
	crows := []commentRow{}
	for _, cm := range s.store.RecentComments(8) {
		name := ""
		if t, ok := c.TopicByID[cm.TopicID]; ok {
			name = t.Name
		}
		crows = append(crows, commentRow{Comment: cm, TopicName: name})
	}
	type popRow struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Subject   string `json:"subject"`
		Views     int    `json:"views"`
		Favorites int    `json:"favorites"`
		Comments  int    `json:"comments"`
	}
	pops := []popRow{}
	if pop, ok := data["popularity"].(map[string]*TopicPop); ok {
		for id, x := range pop {
			t, ok := c.TopicByID[id]
			if !ok || t.Hidden {
				continue
			}
			pops = append(pops, popRow{ID: id, Name: t.Name, Subject: t.SubjectName, Views: x.Views, Favorites: x.Favorites, Comments: x.Comments})
		}
	}
	sort.Slice(pops, func(i, j int) bool {
		return pops[i].Views+pops[i].Favorites*5+pops[i].Comments*3 > pops[j].Views+pops[j].Favorites*5+pops[j].Comments*3
	})
	if len(pops) > 8 {
		pops = pops[:8]
	}
	gradeDist, _ := data["gradeDist"].(map[string]int)
	subjDist, _ := data["subjectDist"].(map[string]int)
	writeJSON(w, http.StatusOK, map[string]any{
		"totals": data["totals"], "today": data["today"], "trend": data["trend"],
		"gradeDist": distList(gradeDist, c), "subjectDist": distList(subjDist, c),
		"recentUsers":    s.store.RecentUsers(8),
		"recentComments": crows,
		"popularity":     pops,
		"system": map[string]any{
			"version": "2.0.0", "started": s.started, "uptimeSeconds": int(time.Since(s.started).Seconds()),
			"dataBytes": s.store.DataBytes(), "appSize": s.appSize, "goVersion": runtime.Version(),
			"topics": len(c.Topics), "quizzes": len(c.Quizzes), "formulas": len(c.Formulas), "library": len(c.Library),
			"ads": len(c.Ads), "subjects": len(c.Subjects),
		},
	})
}

// ---- 用户管理 ----

func userFilterFrom(r *http.Request, page, size int) UserFilter {
	q := r.URL.Query()
	return UserFilter{Q: q.Get("q"), Role: q.Get("role"), Status: q.Get("status"), VIP: q.Get("vip"), Grade: q.Get("grade"), Sort: q.Get("sort"), Page: page, Size: size}
}

func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	page, size := pageArgs(r, 20, 200)
	items, total, facets := s.store.AdminUsers(userFilterFrom(r, page, size))
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": total, "page": page, "size": size, "facets": facets, "me": admin.ID,
	})
}

func csvCell(s string) string {
	if strings.ContainsAny(s, ",\"\n\r") {
		return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
	}
	return s
}

func (s *Server) adminUsersExport(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM，方便 Excel 直接打开
	cw := csv.NewWriter(&buf)
	cw.Write([]string{"用户ID", "用户名", "昵称", "年级", "角色", "状态", "VIP到期", "注册时间", "最近活跃", "最近IP", "专注分钟", "番茄钟", "连续天数", "收藏", "评论", "答题次数", "平均分", "在学学科", "想学学科", "管理员备注"})
	for page := 1; ; page++ {
		items, _, _ := s.store.AdminUsers(userFilterFrom(r, page, 200))
		for _, u := range items {
			status := "正常"
			if u.Banned {
				status = "封禁"
				if u.BannedUntil.IsZero() {
					status = "永久封禁"
				}
			}
			vip := ""
			if u.VIP {
				if u.BannedUntil.IsZero() && u.VIPExpire.Year() > 2100 {
					vip = "永久"
				} else {
					vip = u.VIPExpire.Local().Format("2006-01-02")
				}
			}
			role := "用户"
			if u.Role == RoleAdmin {
				role = "管理员"
			}
			cw.Write([]string{
				u.ID, u.Username, u.Nickname, u.Grade, role, status, vip,
				u.CreatedAt.Local().Format("2006-01-02 15:04"), u.LastSeenAt.Local().Format("2006-01-02 15:04"), u.LastIP,
				strconv.Itoa(u.Stats.FocusMinutes), strconv.Itoa(u.Stats.PomoCount), strconv.Itoa(u.Stats.Streak),
				strconv.Itoa(u.Stats.Favorites), strconv.Itoa(u.Stats.Comments), strconv.Itoa(u.Stats.QuizAttempts), strconv.Itoa(u.Stats.AvgScore),
				strings.Join(u.Learning, " "), strings.Join(u.Goals, " "), u.AdminNote,
			})
		}
		if len(items) < 200 {
			break
		}
	}
	cw.Flush()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="studyhub-users.csv"`)
	_, _ = w.Write(buf.Bytes())
	s.audit(w, r, admin, "export_users", "", "导出用户列表 CSV")
}

func (s *Server) adminUserDetail(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	data := s.store.AdminUserDetail(r.PathValue("id"), s.authToken(r))
	if data == nil {
		writeErr(w, http.StatusNotFound, "not_found", "用户不存在")
		return
	}
	c := s.ct()
	name := func(id string) string {
		if t, ok := c.TopicByID[id]; ok {
			return t.Name
		}
		return ""
	}
	hist := []map[string]any{}
	for _, h := range data["history"].([]HistoryItem) {
		pct := 0
		if h.Duration > 0 {
			pct = int(h.Position / h.Duration * 100)
		}
		hist = append(hist, map[string]any{"topicId": h.TopicID, "topicName": name(h.TopicID), "position": h.Position, "duration": h.Duration, "percent": pct, "updatedAt": h.UpdatedAt})
	}
	data["history"] = hist
	favs := []map[string]any{}
	for _, f := range data["favorites"].([]Favorite) {
		favs = append(favs, map[string]any{"topicId": f.TopicID, "topicName": name(f.TopicID), "folder": f.Folder, "addedAt": f.AddedAt})
	}
	data["favorites"] = favs
	for _, cm := range data["comments"].([]*Comment) {
		cm.TopicName = name(cm.TopicID)
	}
	for _, n := range data["notes"].([]map[string]any) {
		n["topicName"] = name(n["topicId"].(string))
	}
	writeJSON(w, http.StatusOK, data)
}

type adminActionBody struct {
	Role        string   `json:"role"`
	Banned      bool     `json:"banned"`
	Days        int      `json:"days"`
	Reason      string   `json:"reason"`
	Password    string   `json:"password"`
	Revoke      bool     `json:"revoke"`
	Note        string   `json:"note"`
	Nickname    string   `json:"nickname"`
	Bio         string   `json:"bio"`
	Grade       string   `json:"grade"`
	Learning    []string `json:"learning"`
	Goals       []string `json:"goals"`
	AvatarColor string   `json:"avatarColor"`
	AvatarIcon  string   `json:"avatarIcon"`
	AvatarSet   bool     `json:"avatarSet"`
}

func (s *Server) targetUser(w http.ResponseWriter, r *http.Request, selfOK bool) *PublicUser {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return nil
	}
	id := r.PathValue("id")
	if id == admin.ID && !selfOK {
		writeErr(w, http.StatusBadRequest, "self", "不能对自己执行该操作")
		return nil
	}
	u := s.store.FindUserByID(id)
	if u == nil {
		writeErr(w, http.StatusNotFound, "not_found", "用户不存在")
		return nil
	}
	p := publicUser(u)
	return &p
}

func (s *Server) adminUserRole(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	target := s.targetUser(w, r, false)
	if admin == nil || target == nil {
		return
	}
	var body adminActionBody
	if err := decodeBody(r, &body); err != nil || (body.Role != RoleAdmin && body.Role != RoleUser) {
		writeErr(w, http.StatusBadRequest, "bad_request", "角色参数不正确")
		return
	}
	if err := s.store.SetRole(target.ID, body.Role); err != nil {
		if errors.Is(err, ErrLastAdmin) {
			writeErr(w, http.StatusBadRequest, "last_admin", err.Error())
			return
		}
		writeErr(w, http.StatusInternalServerError, "server_error", "设置失败")
		return
	}
	s.audit(w, r, admin, "set_role", target.Username, "角色设为 "+map[string]string{RoleAdmin: "管理员", RoleUser: "普通用户"}[body.Role])
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "role": body.Role})
}

func (s *Server) adminUserBan(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	target := s.targetUser(w, r, false)
	if admin == nil || target == nil {
		return
	}
	var body adminActionBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if body.Banned && body.Days < 0 || body.Days > 3650 {
		writeErr(w, http.StatusBadRequest, "bad_request", "封禁天数不合法")
		return
	}
	if err := s.store.SetBan(target.ID, body.Banned, body.Days, body.Reason); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "操作失败")
		return
	}
	action, detail := "unban", "解除封禁"
	if body.Banned {
		action = "ban"
		detail = fmt.Sprintf("封禁 %d 天；原因：%s", body.Days, body.Reason)
	}
	s.audit(w, r, admin, action, target.Username, detail)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "banned": body.Banned})
}

func (s *Server) adminUserPassword(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	target := s.targetUser(w, r, false)
	if admin == nil || target == nil {
		return
	}
	var body adminActionBody
	if err := decodeBody(r, &body); err != nil || utf8.RuneCountInString(body.Password) < 6 || utf8.RuneCountInString(body.Password) > 64 {
		writeErr(w, http.StatusBadRequest, "bad_request", "新密码长度需在 6~64 位之间")
		return
	}
	if err := s.store.SetPassword(target.ID, body.Password); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "重置失败")
		return
	}
	s.audit(w, r, admin, "reset_password", target.Username, "重置密码并下线全部设备")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) adminUserVip(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	target := s.targetUser(w, r, true)
	if admin == nil || target == nil {
		return
	}
	var body adminActionBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	var u *PublicUser
	var err error
	detail := "取消 VIP"
	if body.Revoke {
		u, err = s.store.RevokeVIP(target.ID)
	} else {
		if body.Days < 0 || body.Days > 36500 {
			body.Days = 0
		}
		u, err = s.store.SetVIP(target.ID, body.Days)
		detail = fmt.Sprintf("开通 VIP %d 天", body.Days)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "操作失败")
		return
	}
	s.audit(w, r, admin, "set_vip", target.Username, detail)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": u})
}

func (s *Server) adminUserProfile(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	target := s.targetUser(w, r, true)
	if admin == nil || target == nil {
		return
	}
	var body adminActionBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	body.Nickname = strings.TrimSpace(body.Nickname)
	if l := utf8.RuneCountInString(body.Nickname); l < 1 || l > 20 {
		writeErr(w, http.StatusBadRequest, "invalid_nickname", "昵称需为 1~20 个字符")
		return
	}
	if utf8.RuneCountInString(body.Bio) > 80 || !allowedGrades[strings.TrimSpace(body.Grade)] {
		writeErr(w, http.StatusBadRequest, "invalid_input", "签名或年级不合法")
		return
	}
	if !allowedAvatar[body.AvatarIcon] || !hexColorRe.MatchString(strings.ToLower(body.AvatarColor)) {
		writeErr(w, http.StatusBadRequest, "invalid_input", "头像设置不合法")
		return
	}
	grade := strings.TrimSpace(body.Grade)
	color := strings.ToLower(body.AvatarColor)
	p, err := s.store.UpdateProfile(target.ID, ProfileInput{
		Nickname: &body.Nickname, Bio: &body.Bio, Grade: &grade, AvatarColor: &color, AvatarIcon: &body.AvatarIcon,
		Learning: s.validSubjects(body.Learning), Goals: s.validSubjects(body.Goals),
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.audit(w, r, admin, "edit_profile", target.Username, "修改用户资料")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": p})
}

func (s *Server) adminUserNote(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	target := s.targetUser(w, r, true)
	if admin == nil || target == nil {
		return
	}
	var body adminActionBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if err := s.store.SetAdminNote(target.ID, body.Note); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.audit(w, r, admin, "admin_note", target.Username, "更新管理员备注")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) adminUserLogout(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	target := s.targetUser(w, r, false)
	if admin == nil || target == nil {
		return
	}
	n := s.store.DeleteUserSessions(target.ID)
	s.audit(w, r, admin, "force_logout", target.Username, fmt.Sprintf("下线 %d 个会话", n))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": n})
}

type adminDeleteBody struct {
	Purge bool `json:"purge"`
}

func (s *Server) adminUserDelete(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	target := s.targetUser(w, r, false)
	if admin == nil || target == nil {
		return
	}
	var body adminDeleteBody
	_ = decodeBody(r, &body)
	if target.Role == RoleAdmin {
		writeErr(w, http.StatusBadRequest, "admin", "管理员账号不能删除，请先降级为普通用户")
		return
	}
	if err := s.store.DeleteUser(target.ID, body.Purge); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "删除失败")
		return
	}
	s.audit(w, r, admin, "delete_user", target.Username, map[bool]string{true: "连同内容一起删除", false: "保留评论（匿名化）"}[body.Purge])
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type batchBody struct {
	IDs     []string `json:"ids"`
	Action  string   `json:"action"`
	All     bool     `json:"all"`
	Q       string   `json:"q"`
	Role    string   `json:"role"`
	Status  string   `json:"status"`
	VIP     string   `json:"vip"`
	Grade   string   `json:"grade"`
	Days    int      `json:"days"`
	Reason  string   `json:"reason"`
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Purge   bool     `json:"purge"`
}

// adminUsersBatch 批量操作：封禁 / 解封 / 下线 / 发站内信 / 删除。ids 为空且 all=true 时作用于当前筛选出的全部用户。
func (s *Server) adminUsersBatch(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body batchBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	ids := body.IDs
	if len(ids) == 0 && body.All {
		ids = nil
		for page := 1; ; page++ {
			items, _, _ := s.store.AdminUsers(UserFilter{Q: body.Q, Role: body.Role, Status: body.Status, VIP: body.VIP, Grade: body.Grade, Page: page, Size: 200})
			for _, u := range items {
				ids = append(ids, u.ID)
			}
			if len(items) < 200 {
				break
			}
		}
	}
	if len(ids) == 0 {
		writeErr(w, http.StatusBadRequest, "empty", "没有选择用户")
		return
	}
	if len(ids) > 2000 {
		ids = ids[:2000]
	}
	n := 0
	for _, id := range ids {
		if id == admin.ID {
			continue
		}
		u := s.store.FindUserByID(id)
		if u == nil {
			continue
		}
		switch body.Action {
		case "ban":
			if err := s.store.SetBan(id, true, body.Days, body.Reason); err == nil {
				n++
			}
		case "unban":
			if err := s.store.SetBan(id, false, 0, ""); err == nil {
				n++
			}
		case "logout":
			s.store.DeleteUserSessions(id)
			n++
		case "message":
			if _, err := s.store.SendMessage([]string{id}, body.Title, body.Content, admin, "admin", ""); err == nil {
				n++
			}
		case "delete":
			if u.Role != RoleAdmin {
				if err := s.store.DeleteUser(id, body.Purge); err == nil {
					n++
				}
			}
		default:
			writeErr(w, http.StatusBadRequest, "bad_request", "未知的批量操作")
			return
		}
	}
	label := map[string]string{"ban": "批量封禁", "unban": "批量解封", "logout": "批量下线", "message": "批量发送站内信", "delete": "批量删除用户"}[body.Action]
	s.audit(w, r, admin, "batch_"+body.Action, "", fmt.Sprintf("%s：影响 %d 个用户", label, n))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "affected": n})
}

func (s *Server) adminKickSession(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	ok := s.store.DeleteSessionBySID(r.PathValue("sid"))
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "会话不存在或已失效")
		return
	}
	s.audit(w, r, admin, "kick_session", r.PathValue("sid"), "下线指定会话")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ---- 评论管理 ----

func (s *Server) adminComments(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	q := r.URL.Query()
	page, size := pageArgs(r, 20, 100)
	items, total := s.store.AdminComments(q.Get("q"), q.Get("status"), q.Get("topic"), page, size)
	c := s.ct()
	for _, cm := range items {
		if t, ok := c.TopicByID[cm.TopicID]; ok {
			cm.TopicName = t.Name
		}
	}
	topics := make([]map[string]any, 0, len(c.Topics))
	for _, t := range c.Topics {
		topics = append(topics, map[string]any{"id": t.ID, "name": t.Name, "subject": t.SubjectName})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page, "size": size, "topics": topics})
}

func (s *Server) adminCommentStatus(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if err := s.store.SetCommentStatus(r.PathValue("id"), body.Status); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "评论不存在或状态不合法")
		return
	}
	s.audit(w, r, admin, "comment_status", r.PathValue("id"), "评论状态设为 "+body.Status)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": body.Status})
}

func (s *Server) adminCommentPin(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body struct {
		Pinned bool `json:"pinned"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if err := s.store.PinComment(r.PathValue("id"), body.Pinned); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "只有顶层评论可以置顶")
		return
	}
	s.audit(w, r, admin, "comment_pin", r.PathValue("id"), map[bool]string{true: "置顶", false: "取消置顶"}[body.Pinned])
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "pinned": body.Pinned})
}

func (s *Server) adminCommentDelete(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	n := s.store.AdminDeleteComment(r.PathValue("id"))
	if n == 0 {
		writeErr(w, http.StatusNotFound, "not_found", "评论不存在")
		return
	}
	s.audit(w, r, admin, "comment_delete", r.PathValue("id"), fmt.Sprintf("彻底删除 %d 条评论", n))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "deleted": n})
}

// ---- 公告 ----

func (s *Server) adminAnnouncements(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	st := s.store.SettingsSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{"items": st.Announcements})
}

func (s *Server) adminAnnouncementSave(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body Announcement
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	body.Title = strings.TrimSpace(body.Title)
	if body.Title == "" {
		writeErr(w, http.StatusBadRequest, "invalid_title", "公告标题不能为空")
		return
	}
	st := s.store.SettingsSnapshot()
	// 切片与指针都与线上共享：先拷贝再改
	list := make([]*Announcement, 0, len(st.Announcements)+1)
	for _, a := range st.Announcements {
		list = append(list, a)
	}
	id := r.PathValue("id")
	now := time.Now()
	if id != "" {
		found := false
		for i, a := range list {
			if a.ID == id {
				cp := body
				cp.ID = id
				cp.CreatedAt = a.CreatedAt
				cp.UpdatedAt = now
				list[i] = &cp
				found = true
				break
			}
		}
		if !found {
			writeErr(w, http.StatusNotFound, "not_found", "公告不存在")
			return
		}
	} else {
		body.ID = newID("an_")
		body.CreatedAt, body.UpdatedAt = now, now
		list = append(list, &body)
	}
	st.Announcements = list
	if err := s.store.SaveSettings(&st); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.audit(w, r, admin, "announcement", body.ID, "保存公告："+body.Title)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "item": body})
}

func (s *Server) adminAnnouncementDelete(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	st := s.store.SettingsSnapshot()
	list := make([]*Announcement, 0, len(st.Announcements))
	for _, a := range st.Announcements {
		if a.ID != r.PathValue("id") {
			list = append(list, a)
		}
	}
	st.Announcements = list
	if err := s.store.SaveSettings(&st); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "删除失败")
		return
	}
	s.audit(w, r, admin, "announcement_delete", r.PathValue("id"), "删除公告")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ---- 站内信 ----

func (s *Server) adminMessages(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	page, size := pageArgs(r, 20, 100)
	items, total := s.store.AllMessages(page, size)
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page})
}

func (s *Server) adminMessageSend(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body struct {
		UserIDs   []string `json:"userIds"`
		Broadcast bool     `json:"broadcast"`
		Title     string   `json:"title"`
		Content   string   `json:"content"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	body.Title = strings.TrimSpace(body.Title)
	body.Content = strings.TrimSpace(body.Content)
	if body.Title == "" || body.Content == "" {
		writeErr(w, http.StatusBadRequest, "invalid_input", "标题和内容不能为空")
		return
	}
	existing := map[string]bool{}
	for _, u := range s.store.UserSnapshot() {
		existing[u.ID] = true
	}
	ids := []string{}
	if !body.Broadcast {
		for _, id := range body.UserIDs {
			if existing[id] {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			writeErr(w, http.StatusBadRequest, "invalid_input", "请选择接收用户")
			return
		}
	}
	if _, err := s.store.SendMessage(ids, body.Title, body.Content, admin, "admin", ""); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "发送失败")
		return
	}
	s.audit(w, r, admin, "send_message", "", fmt.Sprintf("发送站内信「%s」给 %d 人", body.Title, len(ids)))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": len(ids)})
}

func (s *Server) adminMessageDelete(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	if !s.store.DeleteMessage(r.PathValue("id")) {
		writeErr(w, http.StatusNotFound, "not_found", "消息不存在")
		return
	}
	s.audit(w, r, admin, "delete_message", r.PathValue("id"), "删除站内信")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ---- 反馈 / 举报 ----

func (s *Server) adminFeedback(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	status := r.URL.Query().Get("status")
	counts := map[string]int{}
	for _, f := range s.store.ListFeedback("all") {
		counts[f.Status]++
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": s.store.ListFeedback(status), "counts": counts})
}

func (s *Server) adminFeedbackUpdate(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body struct {
		Status string `json:"status"`
		Reply  string `json:"reply"`
		Note   string `json:"note"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if body.Status != "pending" && body.Status != "done" && body.Status != "ignored" {
		writeErr(w, http.StatusBadRequest, "invalid_status", "状态不合法")
		return
	}
	f, err := s.store.UpdateFeedback(r.PathValue("id"), body.Status, body.Reply, body.Note)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "反馈不存在")
		return
	}
	if f.Reply != "" && f.UserID != "" {
		s.store.SendMessage([]string{f.UserID}, "你的反馈有新回复", f.Reply, admin, "admin", "/me")
	}
	s.audit(w, r, admin, "feedback", f.ID, "处理反馈："+f.Status)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "item": f})
}

func (s *Server) adminFeedbackDelete(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	if !s.store.DeleteFeedback(r.PathValue("id")) {
		writeErr(w, http.StatusNotFound, "not_found", "反馈不存在")
		return
	}
	s.audit(w, r, admin, "feedback_delete", r.PathValue("id"), "删除反馈")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) adminReports(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	c := s.ct()
	rows := []map[string]any{}
	for _, rep := range s.store.ListReports(r.URL.Query().Get("status")) {
		_, cm := s.store.Report(rep.ID)
		row := map[string]any{"id": rep.ID, "reason": rep.Reason, "detail": rep.Detail, "status": rep.Status, "createdAt": rep.CreatedAt, "userId": rep.UserID}
		if u := s.store.FindUserByID(rep.UserID); u != nil {
			row["nickname"] = u.Nickname
		}
		if cm != nil {
			topicName := ""
			if t, ok := c.TopicByID[cm.TopicID]; ok {
				topicName = t.Name
			}
			row["comment"] = map[string]any{
				"id": cm.ID, "content": cm.Content, "nickname": cm.Nickname, "status": cm.Status,
				"topicId": cm.TopicID, "topicName": topicName, "createdAt": cm.CreatedAt,
			}
		}
		rows = append(rows, row)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (s *Server) adminReportUpdate(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body struct {
		Action string `json:"action"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	rep, _ := s.store.Report(r.PathValue("id"))
	if rep == nil {
		writeErr(w, http.StatusNotFound, "not_found", "举报记录不存在")
		return
	}
	switch body.Action {
	case "hide":
		s.store.SetCommentStatus(rep.TargetID, "hidden")
		s.store.SetReportStatus(rep.ID, "resolved")
	case "unhide":
		s.store.SetCommentStatus(rep.TargetID, "normal")
		s.store.SetReportStatus(rep.ID, "resolved")
	case "dismiss":
		s.store.SetReportStatus(rep.ID, "dismissed")
	case "reopen":
		s.store.SetReportStatus(rep.ID, "pending")
	default:
		writeErr(w, http.StatusBadRequest, "invalid_action", "未知操作")
		return
	}
	s.audit(w, r, admin, "report", rep.ID, "处理举报："+body.Action)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ---- 站点设置 / 备份 / 日志 ----

func (s *Server) adminGetSettings(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": s.store.SettingsSnapshot()})
}

func (s *Server) adminSaveSettings(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var in SiteSettings
	if err := decodeBody(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if in.SiteName == "" {
		writeErr(w, http.StatusBadRequest, "invalid_input", "站点名称不能为空")
		return
	}
	if len(in.Announcements) == 0 {
		// 公告由独立接口维护；未随设置提交时保留现有公告
		in.Announcements = s.store.SettingsSnapshot().Announcements
	}
	if err := s.store.SaveSettings(&in); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "site_settings", "", "保存站点设置")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": in})
}

func (s *Server) adminBackup(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	raw, err := s.store.Raw()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "备份失败")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="studyhub-backup-`+time.Now().Format("20060102-1504")+`.json"`)
	_, _ = w.Write(raw)
	s.audit(w, r, admin, "backup", "", "下载数据备份")
}

func (s *Server) adminResetStats(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body struct {
		Confirm string `json:"confirm"`
	}
	if err := decodeBody(r, &body); err != nil || body.Confirm != "RESET" {
		writeErr(w, http.StatusBadRequest, "confirm", "请输入确认标记后再执行")
		return
	}
	s.store.ResetStats()
	s.audit(w, r, admin, "reset_stats", "", "清空播放量 / 广告 / 每日统计")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) adminLogs(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	kind := r.URL.Query().Get("kind")
	page, size := pageArgs(r, 30, 100)
	admins := map[string]string{}
	for _, u := range s.store.UserSnapshot() {
		if u.Role == RoleAdmin {
			admins[u.ID] = u.Nickname
		}
	}
	if kind == "login" {
		items, total := s.store.LoginLogPage(page, size, r.URL.Query().Get("result"))
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page})
		return
	}
	q := r.URL.Query()
	items, total := s.store.AuditPage(page, size, q.Get("admin"), q.Get("action"))
	for i := range items {
		if n, ok := admins[items[i].AdminID]; ok {
			items[i].AdminName = n
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page, "admins": admins})
}
