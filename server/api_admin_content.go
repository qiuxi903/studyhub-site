package main

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"
)

// 本文件：管理后台的内容管理接口。所有修改写入覆盖层（见 store_content.go），
// 修改后调用 rebuildContent() 让新内容立即生效（无需重启）。

func (s *Server) adminContentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/admin/content/summary", s.adminContentSummary)

	mux.HandleFunc("GET /api/admin/subjects", s.adminSubjects)
	mux.HandleFunc("POST /api/admin/subjects", s.adminSubjectCreate)
	mux.HandleFunc("POST /api/admin/subjects/order", s.adminSubjectsOrder)
	mux.HandleFunc("PUT /api/admin/subjects/{id}", s.adminSubjectSave)
	mux.HandleFunc("DELETE /api/admin/subjects/{id}", s.adminSubjectDelete)
	mux.HandleFunc("POST /api/admin/subjects/{id}/restore", s.adminRestore("subject"))

	mux.HandleFunc("GET /api/admin/topics", s.adminTopics)
	mux.HandleFunc("POST /api/admin/topics", s.adminTopicCreate)
	mux.HandleFunc("POST /api/admin/topics/order", s.adminTopicsOrder)
	mux.HandleFunc("POST /api/admin/topics/bili", s.adminBiliResolve)
	mux.HandleFunc("GET /api/admin/topics/{id}", s.adminTopicGet)
	mux.HandleFunc("PUT /api/admin/topics/{id}", s.adminTopicSave)
	mux.HandleFunc("DELETE /api/admin/topics/{id}", s.adminTopicDelete)
	mux.HandleFunc("POST /api/admin/topics/{id}/restore", s.adminRestore("topic"))

	mux.HandleFunc("GET /api/admin/quizzes", s.adminQuizzes)
	mux.HandleFunc("POST /api/admin/quizzes", s.adminQuizCreate)
	mux.HandleFunc("PUT /api/admin/quizzes/{id}", s.adminQuizSave)
	mux.HandleFunc("DELETE /api/admin/quizzes/{id}", s.adminEntityDelete("quiz"))
	mux.HandleFunc("POST /api/admin/quizzes/{id}/restore", s.adminRestore("quiz"))

	mux.HandleFunc("GET /api/admin/formulas", s.adminFormulas)
	mux.HandleFunc("POST /api/admin/formulas", s.adminFormulaCreate)
	mux.HandleFunc("PUT /api/admin/formulas/{id}", s.adminFormulaSave)
	mux.HandleFunc("DELETE /api/admin/formulas/{id}", s.adminEntityDelete("formula"))
	mux.HandleFunc("POST /api/admin/formulas/{id}/restore", s.adminRestore("formula"))

	mux.HandleFunc("GET /api/admin/library", s.adminLibrary)
	mux.HandleFunc("POST /api/admin/library", s.adminLibraryCreate)
	mux.HandleFunc("PUT /api/admin/library/{id}", s.adminLibrarySave)
	mux.HandleFunc("DELETE /api/admin/library/{id}", s.adminEntityDelete("doc"))
	mux.HandleFunc("POST /api/admin/library/{id}/restore", s.adminRestore("doc"))

	mux.HandleFunc("GET /api/admin/ads", s.adminAds)
	mux.HandleFunc("PUT /api/admin/ads/{id}", s.adminAdSave)
	mux.HandleFunc("POST /api/admin/ads/order", s.adminAdsOrder)
}

var idSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,40}$`)

func validGrades(list []string) []string {
	out := []string{}
	for _, g := range list {
		for _, def := range gradeDefs {
			if def.ID == g && !containsString(out, g) {
				out = append(out, g)
			}
		}
	}
	return out
}

func (s *Server) adminContentSummary(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	c := s.ct()
	topics, quizzes, formulas, docs, ads, subjects := s.store.OverlayEdited()
	writeJSON(w, http.StatusOK, map[string]any{
		"subjects": len(c.Subjects), "topics": len(c.Topics), "quizzes": len(c.Quizzes),
		"formulas": len(c.Formulas), "library": len(c.Library), "ads": len(c.Ads),
		"edited": map[string]int{
			"subjects": len(subjects), "topics": len(topics), "quizzes": len(quizzes),
			"formulas": len(formulas), "library": len(docs), "ads": len(ads),
		},
		"hidden": map[string]int{
			"topics": countHiddenTopics(c), "quizzes": countHiddenQuizzes(c),
		},
	})
}

func countHiddenTopics(c *Content) int {
	n := 0
	for _, t := range c.Topics {
		if t.Hidden {
			n++
		}
	}
	return n
}

func countHiddenQuizzes(c *Content) int {
	n := 0
	for _, q := range c.Quizzes {
		if q.Hidden {
			n++
		}
	}
	return n
}

// ---- 学科 ----

func (s *Server) adminSubjects(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	c := s.ct()
	_, _, _, _, _, edited := s.store.OverlayEdited()
	rows := []map[string]any{}
	for _, sub := range c.Subjects {
		topics, extra := []string{}, []string{}
		for _, id := range sub.Topics {
			if _, ok := c.TopicByID[id]; ok {
				topics = append(topics, id)
			}
		}
		for _, id := range sub.Extra {
			if _, ok := c.TopicByID[id]; ok {
				extra = append(extra, id)
			}
		}
		rows = append(rows, map[string]any{
			"id": sub.ID, "name": sub.Name, "icon": sub.Icon, "color": sub.Color, "intro": sub.Intro,
			"hidden": sub.Hidden, "topics": topics, "extra": extra, "topicCount": len(topics) + len(extra),
			"edited": edited[sub.ID], "inBase": s.base.SubjectByID[sub.ID] != nil,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows})
}

type subjectBody struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Icon   string   `json:"icon"`
	Color  []string `json:"color"`
	Intro  string   `json:"intro"`
	Hidden bool     `json:"hidden"`
	Topics []string `json:"topics"`
	Extra  []string `json:"extra"`
}

func (s *Server) cleanSubjectBody(body *subjectBody) error {
	body.ID = strings.ToLower(strings.TrimSpace(body.ID))
	body.Name = strings.TrimSpace(body.Name)
	body.Icon = strings.TrimSpace(body.Icon)
	body.Intro = strings.TrimSpace(body.Intro)
	if utf8.RuneCountInString(body.Name) < 1 || utf8.RuneCountInString(body.Name) > 12 {
		return errors.New("学科名称需为 1~12 个字")
	}
	if len(body.Color) == 0 {
		body.Color = []string{"#5b8cff", "#5b8cff"}
	}
	if !hexColorRe.MatchString(body.Color[0]) {
		return errors.New("学科颜色格式不正确")
	}
	color := strings.ToLower(body.Color[0])
	body.Color = []string{color, color}
	if body.Icon == "" {
		body.Icon = "book"
	}
	return nil
}

func (s *Server) adminSubjectCreate(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body subjectBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if err := s.cleanSubjectBody(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	c := s.ct()
	if body.ID == "" {
		body.ID = "s-" + newID("")[:6]
	}
	if !idSlugRe.MatchString(body.ID) {
		writeErr(w, http.StatusBadRequest, "invalid_id", "学科 ID 只能包含小写字母、数字、短横线")
		return
	}
	if _, ok := c.SubjectByID[body.ID]; ok {
		writeErr(w, http.StatusConflict, "exists", "学科 ID 已存在")
		return
	}
	max := 0
	for _, sub := range c.Subjects {
		if sub.Order > max {
			max = sub.Order
		}
	}
	sub := &Subject{ID: body.ID, Name: body.Name, Icon: body.Icon, Color: body.Color, Intro: body.Intro, Topics: []string{}, Extra: []string{}, Order: max + 1}
	if err := s.store.putSubject(sub); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "subject_create", sub.ID, "新建学科 "+sub.Name)
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "subject": sub})
}

func (s *Server) adminSubjectsOrder(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body struct {
		IDs []string `json:"ids"`
	}
	if err := decodeBody(r, &body); err != nil || len(body.IDs) == 0 {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if err := s.store.setContentOrder("subjects", body.IDs); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "subject_order", "", "调整学科顺序")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) adminSubjectSave(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body subjectBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if err := s.cleanSubjectBody(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	c := s.ct()
	cur, ok := c.SubjectByID[r.PathValue("id")]
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "学科不存在")
		return
	}
	// 知识点归属校验 + 跨学科移动（同时改知识点自己的 Subject）
	topics, extra := []string{}, []string{}
	seen := map[string]bool{}
	move := func(list []string) []string {
		out := []string{}
		for _, id := range list {
			t, ok := c.TopicByID[id]
			if !ok || seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, id)
			if t.Subject != cur.ID {
				cp := *t
				cp.Subject = cur.ID
				_ = s.store.putTopic(s.cleanTopicRecord(&cp))
			}
		}
		return out
	}
	topics, extra = move(body.Topics), move(body.Extra)
	sub := &Subject{ID: cur.ID, Name: body.Name, Icon: body.Icon, Color: body.Color, Intro: body.Intro, Hidden: body.Hidden, Topics: topics, Extra: extra, Order: cur.Order}
	if err := s.store.putSubject(sub); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "subject_update", sub.ID, "编辑学科 "+sub.Name)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "subject": sub})
}

func (s *Server) adminSubjectDelete(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	c := s.ct()
	id := r.PathValue("id")
	cur, ok := c.SubjectByID[id]
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "学科不存在")
		return
	}
	used := 0
	for _, t := range c.Topics {
		if t.Subject == id {
			used++
		}
	}
	if used > 0 {
		writeErr(w, http.StatusBadRequest, "not_empty", fmt.Sprintf("该学科下还有 %d 个知识点，请先移动或删除它们", used))
		return
	}
	if err := s.store.deleteEntity("subject", id, s.base.SubjectByID[id] != nil); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "删除失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "subject_delete", id, "删除学科 "+cur.Name)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ---- 知识点 ----

type topicBody struct {
	ID       string   `json:"id"`
	Subject  string   `json:"subject"`
	Name     string   `json:"name"`
	Icon     string   `json:"icon"`
	Featured bool     `json:"featured"`
	Hot      bool     `json:"hot"`
	Hidden   bool     `json:"hidden"`
	Grades   []string `json:"grades"`
	Brief    string   `json:"brief"`
	Points   []Point  `json:"points"`
	BVID     string   `json:"bvid"`
	Video    string   `json:"video"`
	Duration int      `json:"duration"`
	Order    int      `json:"order"`
	List     string   `json:"list"`
}

// cleanTopicRecord 去掉由 finalize 计算出来的字段，覆盖层里只存「原始可编辑数据」。
func (s *Server) cleanTopicRecord(t *Topic) *Topic {
	t.SubjectName = ""
	t.Poster = ""
	t.VideoSource = ""
	if t.BVID != "" {
		t.Video = ""
		t.VideoURL = ""
	}
	return t
}

func (s *Server) adminTopics(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	c := s.ct()
	q := r.URL.Query()
	kw := strings.ToLower(strings.TrimSpace(q.Get("q")))
	subject := q.Get("subject")
	page, size := pageArgs(r, 20, 200)
	topics, _, _, _, _, _ := s.store.OverlayEdited()
	pop := s.store.Popularity()
	rows := []map[string]any{}
	for _, t := range c.Topics {
		if subject != "" && t.Subject != subject {
			continue
		}
		if kw != "" && !strings.Contains(strings.ToLower(t.Name+" "+t.Brief+" "+t.ID), kw) {
			continue
		}
		p := pop[t.ID]
		if p == nil {
			p = &TopicPop{}
		}
		rows = append(rows, map[string]any{
			"id": t.ID, "name": t.Name, "subject": t.Subject, "subjectName": t.SubjectName,
			"grades": t.Grades, "featured": t.Featured, "hot": t.Hot, "hidden": t.Hidden, "order": t.Order,
			"duration": t.Duration, "bvid": t.BVID, "videoSource": t.VideoSource,
			"views": t.Views + s.store.Views(t.ID), "favorites": p.Favorites, "comments": p.Comments,
			"pointsCount": len(t.Points), "edited": topics[t.ID], "inBase": s.base.TopicByID[t.ID] != nil,
			"videoTitle": t.VideoTitle,
		})
	}
	total := len(rows)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows[start:end], "total": total, "page": page, "size": size})
}

func (s *Server) adminTopicGet(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	c := s.ct()
	t, ok := c.TopicByID[r.PathValue("id")]
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	var base *Topic
	if b, ok := s.base.TopicByID[r.PathValue("id")]; ok {
		cp := *b
		base = &cp
	}
	writeJSON(w, http.StatusOK, map[string]any{"topic": t, "base": base})
}

func (s *Server) adminBiliResolve(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	var body struct {
		BVID string `json:"bvid"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	// BV 号区分大小写（B 站接口对大小写敏感），只去空白、不转换大小写
	body.BVID = strings.TrimSpace(body.BVID)
	info, err := s.bili.Resolve(r.Context(), body.BVID)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "bili_error", "无法解析该视频："+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"info": info})
}

func (s *Server) maxTopicOrder() int {
	max := 0
	for _, t := range s.ct().Topics {
		if t.Order > max {
			max = t.Order
		}
	}
	return max
}

// topicFromRequest 把后台提交的表单转成知识点记录。
func (s *Server) topicFromRequest(w http.ResponseWriter, r *http.Request, cur *Topic, body *topicBody) (*Topic, error) {
	body.Name = strings.TrimSpace(body.Name)
	body.Brief = strings.TrimSpace(body.Brief)
	body.BVID = strings.TrimSpace(body.BVID)
	body.Icon = strings.TrimSpace(body.Icon)
	if utf8.RuneCountInString(body.Name) < 1 || utf8.RuneCountInString(body.Name) > 40 {
		return nil, errors.New("知识点名称需为 1~40 个字")
	}
	c := s.ct()
	sub, ok := c.SubjectByID[body.Subject]
	if !ok {
		return nil, errors.New("请选择所属学科")
	}
	_ = sub
	if utf8.RuneCountInString(body.Brief) > 200 {
		return nil, errors.New("简介不能超过 200 字")
	}
	points := []Point{}
	for _, p := range body.Points {
		p.Text = strings.TrimSpace(p.Text)
		if p.Text == "" {
			continue
		}
		if p.Time < 0 {
			p.Time = 0
		}
		if utf8.RuneCountInString(p.Text) > 300 {
			return nil, errors.New("单个要点不能超过 300 字")
		}
		if len(points) >= 30 {
			break
		}
		points = append(points, p)
	}
	t := &Topic{
		Subject: body.Subject, Name: body.Name, Icon: body.Icon, Featured: body.Featured, Hot: body.Hot, Hidden: body.Hidden,
		Grades: validGrades(body.Grades), Brief: body.Brief, Points: points, BVID: body.BVID,
		Duration: body.Duration, Order: body.Order,
	}
	if cur != nil {
		t.ID = cur.ID
		t.Views = cur.Views
		t.CID, t.Cover, t.VideoTitle, t.VideoAuthor = cur.CID, cur.Cover, cur.VideoTitle, cur.VideoAuthor
	}
	if body.BVID != "" {
		if !bvidPattern.MatchString(body.BVID) {
			return nil, errors.New("BV 号格式不正确（形如 BV1xx411c7mD）")
		}
		// 只在换了视频、或还没有解析信息时调用 B 站接口
		if cur == nil || cur.BVID != body.BVID || cur.CID == 0 || cur.Cover == "" || cur.VideoTitle == "" {
			info, err := s.bili.Resolve(r.Context(), body.BVID)
			if err != nil {
				return nil, fmt.Errorf("无法解析视频 %s：%v", body.BVID, err)
			}
			t.VideoTitle, t.VideoAuthor, t.Cover, t.CID = info.Title, info.Author, info.Pic, info.CID
			if info.Duration > 0 {
				t.Duration = info.Duration
			}
		}
		t.Video = ""
	} else {
		t.CID, t.Cover, t.VideoTitle, t.VideoAuthor = 0, "", "", ""
		t.Duration = body.Duration
		t.Video = strings.TrimSpace(body.Video)
		if t.Video != "" && !strings.HasPrefix(t.Video, "/media/") && !strings.HasPrefix(t.Video, "/api/") && !strings.HasPrefix(t.Video, "http") {
			return nil, errors.New("视频地址需以 /media/ 或 http 开头")
		}
	}
	return s.cleanTopicRecord(t), nil
}

// removeTopicFromSubjects 把知识点从所有学科的 topics/extra 列表里移除，返回被改动的学科 ID。
func (s *Server) removeTopicFromSubjects(topicID string) []string {
	c := s.ct()
	changed := []string{}
	for _, sub := range c.Subjects {
		inTopics := containsString(sub.Topics, topicID)
		inExtra := containsString(sub.Extra, topicID)
		if !inTopics && !inExtra {
			continue
		}
		cp := sub
		cp.Topics = removeFromList(sub.Topics, topicID)
		cp.Extra = removeFromList(sub.Extra, topicID)
		_ = s.store.putSubject(&cp)
		changed = append(changed, sub.ID)
	}
	return changed
}

func removeFromList(list []string, v string) []string {
	out := make([]string, 0, len(list))
	for _, x := range list {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}

// addTopicToSubject 把知识点加入学科列表（默认拓展词条，即首页带 emoji 的专题区）。
func (s *Server) addTopicToSubject(subjectID, topicID, list string) {
	c := s.ct()
	sub, ok := c.SubjectByID[subjectID]
	if !ok {
		return
	}
	cp := *sub
	if list == "topics" {
		cp.Topics = append(append([]string{}, sub.Topics...), topicID)
	} else {
		cp.Extra = append(append([]string{}, sub.Extra...), topicID)
	}
	_ = s.store.putSubject(&cp)
}

func (s *Server) adminTopicCreate(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body topicBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	body.ID = strings.ToLower(strings.TrimSpace(body.ID))
	if body.ID == "" {
		body.ID = "t-" + newID("")[:6]
	}
	if !idSlugRe.MatchString(body.ID) {
		writeErr(w, http.StatusBadRequest, "invalid_id", "知识点 ID 只能包含小写字母、数字、短横线")
		return
	}
	if _, ok := c.TopicByID[body.ID]; ok {
		writeErr(w, http.StatusConflict, "exists", "知识点 ID 已存在")
		return
	}
	if body.Order <= 0 {
		body.Order = s.maxTopicOrder() + 1
	}
	t, err := s.topicFromRequest(w, r, nil, &body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	t.ID = body.ID
	if err := s.store.putTopic(t); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.addTopicToSubject(t.Subject, t.ID, body.List)
	s.rebuildContent()
	s.audit(w, r, admin, "topic_create", t.ID, "新建知识点 "+t.Name)
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "topic": t})
}

func (s *Server) adminTopicSave(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body topicBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	cur, ok := c.TopicByID[r.PathValue("id")]
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	t, err := s.topicFromRequest(w, r, cur, &body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	if cur.Subject != t.Subject {
		// 跨学科移动：先从旧学科移除，再加入新学科
		s.removeTopicFromSubjects(t.ID)
		s.addTopicToSubject(t.Subject, t.ID, "extra")
	}
	if err := s.store.putTopic(t); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "topic_update", t.ID, "编辑知识点 "+t.Name)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "topic": s.ct().TopicByID[t.ID]})
}

func (s *Server) adminTopicDelete(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	c := s.ct()
	id := r.PathValue("id")
	cur, ok := c.TopicByID[id]
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "知识点不存在")
		return
	}
	// 连同该知识点的随堂练习一起删除
	quizIDs := map[string]bool{}
	for _, q := range c.Quizzes {
		if q.Topic == id {
			quizIDs[q.ID] = true
		}
	}
	if err := s.store.deleteTopic(id, quizIDs, func(qid string) bool { return s.base.QuizByID[qid] != nil }, s.base.TopicByID[id] != nil); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "删除失败")
		return
	}
	s.removeTopicFromSubjects(id)
	s.rebuildContent()
	s.audit(w, r, admin, "topic_delete", id, "删除知识点 "+cur.Name)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type orderBody struct {
	Subject string   `json:"subject"`
	Topics  []string `json:"topics"`
	Extra   []string `json:"extra"`
}

// adminTopicsOrder 保存某学科下主词条 / 拓展词条的顺序。
func (s *Server) adminTopicsOrder(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body orderBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	sub, ok := c.SubjectByID[body.Subject]
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "学科不存在")
		return
	}
	filter := func(list []string) []string {
		out := []string{}
		seen := map[string]bool{}
		for _, id := range list {
			if _, ok := c.TopicByID[id]; ok && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
		return out
	}
	cp := *sub
	cp.Topics, cp.Extra = filter(body.Topics), filter(body.Extra)
	if err := s.store.putSubject(&cp); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "topic_order", sub.ID, "调整知识点顺序")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// adminRestore 撤销对内置实体的修改 / 删除，恢复为 content.json 的原始内容。
func (s *Server) adminRestore(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		admin := s.requireAdmin(w, r)
		if admin == nil {
			return
		}
		id := r.PathValue("id")
		if err := s.store.restoreEntity(kind, id); err != nil {
			writeErr(w, http.StatusInternalServerError, "server_error", "恢复失败")
			return
		}
		s.rebuildContent()
		s.audit(w, r, admin, "restore_"+kind, id, "恢复为内置内容")
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func (s *Server) adminEntityDelete(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		admin := s.requireAdmin(w, r)
		if admin == nil {
			return
		}
		id := r.PathValue("id")
		if err := s.store.deleteEntity(kind, id, s.baseEntityExists(kind, id)); err != nil {
			writeErr(w, http.StatusInternalServerError, "server_error", "删除失败")
			return
		}
		s.rebuildContent()
		s.audit(w, r, admin, "delete_"+kind, id, "删除内容")
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func (s *Server) baseEntityExists(kind, id string) bool {
	switch kind {
	case "quiz":
		return s.base.QuizByID[id] != nil
	case "formula":
		for _, f := range s.base.Formulas {
			if f.ID == id {
				return true
			}
		}
	case "doc":
		return s.base.LibraryByID[id] != nil
	case "ad":
		for _, a := range s.base.Ads {
			if a.ID == id {
				return true
			}
		}
	}
	return false
}

// ---- 题库 ----

type quizBody struct {
	ID      string   `json:"id"`
	Subject string   `json:"subject"`
	Topic   string   `json:"topic"`
	Stem    string   `json:"stem"`
	Options []string `json:"options"`
	Answer  int      `json:"answer"`
	Explain string   `json:"explain"`
	Hidden  bool     `json:"hidden"`
}

func (s *Server) adminQuizzes(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	c := s.ct()
	q := r.URL.Query()
	kw := strings.ToLower(strings.TrimSpace(q.Get("q")))
	_, edited, _, _, _, _ := s.store.OverlayEdited()
	rows := []map[string]any{}
	for _, quiz := range c.Quizzes {
		if q.Get("subject") != "" && quiz.Subject != q.Get("subject") {
			continue
		}
		if kw != "" && !strings.Contains(strings.ToLower(quiz.Stem+" "+strings.Join(quiz.Options, " ")+" "+quiz.ID), kw) {
			continue
		}
		topicName := ""
		if t, ok := c.TopicByID[quiz.Topic]; ok {
			topicName = t.Name
		}
		rows = append(rows, map[string]any{
			"quiz": quiz, "topicName": topicName, "subjectName": subjectNameOf(c, quiz.Subject),
			"edited": edited[quiz.ID], "inBase": s.base.QuizByID[quiz.ID] != nil,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows, "total": len(rows)})
}

func subjectNameOf(c *Content, id string) string {
	if sub, ok := c.SubjectByID[id]; ok {
		return sub.Name
	}
	return id
}

func (s *Server) cleanQuiz(body *quizBody) error {
	body.Stem = strings.TrimSpace(body.Stem)
	body.Explain = strings.TrimSpace(body.Explain)
	if utf8.RuneCountInString(body.Stem) < 1 || utf8.RuneCountInString(body.Stem) > 500 {
		return errors.New("题干需为 1~500 个字")
	}
	opts := []string{}
	for _, o := range body.Options {
		o = strings.TrimSpace(o)
		if o != "" {
			opts = append(opts, o)
		}
		if len(opts) >= 6 {
			break
		}
	}
	if len(opts) < 2 {
		return errors.New("至少需要 2 个选项")
	}
	if body.Answer < 0 || body.Answer >= len(opts) {
		return errors.New("请选择正确的答案选项")
	}
	body.Options = opts
	return nil
}

func (s *Server) adminQuizCreate(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body quizBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	body.ID = strings.ToLower(strings.TrimSpace(body.ID))
	if body.ID == "" {
		body.ID = "q-" + newID("")[:6]
	}
	if _, ok := c.QuizByID[body.ID]; ok {
		writeErr(w, http.StatusConflict, "exists", "题目 ID 已存在")
		return
	}
	if err := s.cleanQuiz(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	if t, ok := c.TopicByID[body.Topic]; ok && body.Subject == "" {
		body.Subject = t.Subject
	}
	if _, ok := c.SubjectByID[body.Subject]; !ok {
		writeErr(w, http.StatusBadRequest, "invalid_input", "请选择所属学科")
		return
	}
	max := 0
	for _, q := range c.Quizzes {
		if q.Order > max {
			max = q.Order
		}
	}
	quiz := &Quiz{ID: body.ID, Subject: body.Subject, Topic: body.Topic, Stem: body.Stem, Options: body.Options, Answer: body.Answer, Explain: body.Explain, Hidden: body.Hidden, Order: max + 1}
	if err := s.store.putQuiz(quiz); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "quiz_create", quiz.ID, "新建题目")
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "quiz": quiz})
}

func (s *Server) adminQuizSave(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body quizBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	cur, ok := c.QuizByID[r.PathValue("id")]
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "题目不存在")
		return
	}
	if err := s.cleanQuiz(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	if t, ok := c.TopicByID[body.Topic]; ok && body.Subject == "" {
		body.Subject = t.Subject
	}
	if _, ok := c.SubjectByID[body.Subject]; !ok {
		writeErr(w, http.StatusBadRequest, "invalid_input", "请选择所属学科")
		return
	}
	quiz := &Quiz{ID: cur.ID, Subject: body.Subject, Topic: body.Topic, Stem: body.Stem, Options: body.Options, Answer: body.Answer, Explain: body.Explain, Hidden: body.Hidden, Order: cur.Order}
	if err := s.store.putQuiz(quiz); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "quiz_update", quiz.ID, "编辑题目")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "quiz": quiz})
}

// ---- 公式 ----

type formulaBody struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Name     string `json:"name"`
	Expr     string `json:"expr"`
	Note     string `json:"note"`
}

func (s *Server) adminFormulas(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	c := s.ct()
	_, _, edited, _, _, _ := s.store.OverlayEdited()
	rows := []map[string]any{}
	for _, f := range c.Formulas {
		rows = append(rows, map[string]any{"formula": f, "edited": edited[f.ID], "inBase": s.baseEntityExists("formula", f.ID)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (s *Server) cleanFormula(body *formulaBody) error {
	body.Category = strings.TrimSpace(body.Category)
	body.Name = strings.TrimSpace(body.Name)
	body.Expr = strings.TrimSpace(body.Expr)
	body.Note = strings.TrimSpace(body.Note)
	if body.Category == "" || utf8.RuneCountInString(body.Category) > 20 {
		return errors.New("分类不能为空且不超过 20 字")
	}
	if body.Name == "" || utf8.RuneCountInString(body.Name) > 40 {
		return errors.New("公式名称需为 1~40 个字")
	}
	if body.Expr == "" || utf8.RuneCountInString(body.Expr) > 200 {
		return errors.New("公式内容需为 1~200 个字")
	}
	return nil
}

func (s *Server) adminFormulaCreate(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body formulaBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	body.ID = strings.ToLower(strings.TrimSpace(body.ID))
	if body.ID == "" {
		body.ID = "f-" + newID("")[:6]
	}
	if err := s.cleanFormula(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	for _, f := range c.Formulas {
		if f.ID == body.ID {
			writeErr(w, http.StatusConflict, "exists", "公式 ID 已存在")
			return
		}
	}
	f := &Formula{ID: body.ID, Category: body.Category, Name: body.Name, Expr: body.Expr, Note: body.Note}
	if err := s.store.putFormula(f); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "formula_create", f.ID, "新建公式 "+f.Name)
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "formula": f})
}

func (s *Server) adminFormulaSave(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body formulaBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	cur := -1
	for i, f := range c.Formulas {
		if f.ID == r.PathValue("id") {
			cur = i
			break
		}
	}
	if cur < 0 {
		writeErr(w, http.StatusNotFound, "not_found", "公式不存在")
		return
	}
	if err := s.cleanFormula(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	f := &Formula{ID: c.Formulas[cur].ID, Category: body.Category, Name: body.Name, Expr: body.Expr, Note: body.Note}
	if err := s.store.putFormula(f); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "formula_update", f.ID, "编辑公式 "+f.Name)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "formula": f})
}

// ---- 资料库 ----

type libraryBody struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Subject string `json:"subject"`
	Desc    string `json:"desc"`
	VIP     bool   `json:"vip"`
	Hidden  bool   `json:"hidden"`
	Content string `json:"content"`
}

func (s *Server) adminLibrary(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	c := s.ct()
	_, _, _, edited, _, _ := s.store.OverlayEdited()
	rows := []map[string]any{}
	for _, d := range c.Library {
		rows = append(rows, map[string]any{
			"doc": d, "content": c.LibraryContent[d.ID], "subjectName": subjectNameOf(c, d.Subject),
			"downloads": s.store.DownloadCount(d.ID), "edited": edited[d.ID], "inBase": s.base.LibraryByID[d.ID] != nil,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (s *Server) cleanLibrary(body *libraryBody) error {
	body.Title = strings.TrimSpace(body.Title)
	body.Desc = strings.TrimSpace(body.Desc)
	if utf8.RuneCountInString(body.Title) < 1 || utf8.RuneCountInString(body.Title) > 60 {
		return errors.New("资料标题需为 1~60 个字")
	}
	if utf8.RuneCountInString(body.Desc) > 200 {
		return errors.New("简介不能超过 200 字")
	}
	return nil
}

func (s *Server) adminLibraryCreate(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body libraryBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	body.ID = strings.ToLower(strings.TrimSpace(body.ID))
	if body.ID == "" {
		body.ID = "doc-" + newID("")[:6]
	}
	if err := s.cleanLibrary(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	if _, ok := c.LibraryByID[body.ID]; ok {
		writeErr(w, http.StatusConflict, "exists", "资料 ID 已存在")
		return
	}
	if _, ok := c.SubjectByID[body.Subject]; !ok {
		writeErr(w, http.StatusBadRequest, "invalid_input", "请选择所属学科")
		return
	}
	doc := &LibraryDoc{ID: body.ID, Title: body.Title, Subject: body.Subject, Desc: body.Desc, VIP: body.VIP, Hidden: body.Hidden}
	if err := s.store.putDoc(doc, body.Content); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "library_create", doc.ID, "新建资料 "+doc.Title)
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "doc": doc})
}

func (s *Server) adminLibrarySave(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body libraryBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	cur, ok := c.LibraryByID[r.PathValue("id")]
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "资料不存在")
		return
	}
	if err := s.cleanLibrary(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_input", err.Error())
		return
	}
	if _, ok := c.SubjectByID[body.Subject]; !ok {
		writeErr(w, http.StatusBadRequest, "invalid_input", "请选择所属学科")
		return
	}
	doc := &LibraryDoc{ID: cur.ID, Title: body.Title, Subject: body.Subject, File: cur.File, Desc: body.Desc, VIP: body.VIP, Hidden: body.Hidden}
	if err := s.store.putDoc(doc, body.Content); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "library_update", doc.ID, "编辑资料 "+doc.Title)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "doc": doc})
}

// ---- 广告位 ----

type adBody struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Link     string `json:"link"`
	Subject  string `json:"subject"`
	Side     string `json:"side"`
	Hidden   bool   `json:"hidden"`
}

func (s *Server) adminAds(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	c := s.ct()
	_, _, _, _, edited, _ := s.store.OverlayEdited()
	rows := []map[string]any{}
	for _, ad := range c.Ads {
		rows = append(rows, map[string]any{"ad": ad, "stats": s.store.ListAdStats([]Ad{ad})[0], "edited": edited[ad.ID], "inBase": s.baseEntityExists("ad", ad.ID)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (s *Server) adminAdSave(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body adBody
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	c := s.ct()
	var cur *Ad
	for i := range c.Ads {
		if c.Ads[i].ID == r.PathValue("id") {
			cp := c.Ads[i]
			cur = &cp
			break
		}
	}
	if cur == nil {
		writeErr(w, http.StatusNotFound, "not_found", "广告位不存在")
		return
	}
	body.Title = strings.TrimSpace(body.Title)
	body.Subtitle = strings.TrimSpace(body.Subtitle)
	body.Link = strings.TrimSpace(body.Link)
	if body.Title == "" || utf8.RuneCountInString(body.Title) > 20 {
		writeErr(w, http.StatusBadRequest, "invalid_input", "标题需为 1~20 个字")
		return
	}
	if body.Side != "right" {
		body.Side = "left"
	}
	cur.Title, cur.Subtitle, cur.Link, cur.Subject, cur.Side, cur.Hidden = body.Title, body.Subtitle, body.Link, body.Subject, body.Side, body.Hidden
	if err := s.store.putAd(cur); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "ad_update", cur.ID, "编辑广告位 "+cur.Title)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "ad": cur})
}

func (s *Server) adminAdsOrder(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var body struct {
		IDs []string `json:"ids"`
	}
	if err := decodeBody(r, &body); err != nil || len(body.IDs) == 0 {
		writeErr(w, http.StatusBadRequest, "bad_request", "请求格式错误")
		return
	}
	if err := s.store.setContentOrder("ads", body.IDs); err != nil {
		writeErr(w, http.StatusInternalServerError, "server_error", "保存失败")
		return
	}
	s.rebuildContent()
	s.audit(w, r, admin, "ad_order", "", "调整广告位顺序")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
