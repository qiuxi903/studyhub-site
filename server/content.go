package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
)

type Site struct {
	Name      string `json:"name"`
	Slogan    string `json:"slogan"`
	Countdown string `json:"countdown"`
	ICP       string `json:"icp"`
}

type NavItem struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	To    string `json:"to"`
}

type Subject struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Icon   string   `json:"icon"`
	Color  []string `json:"color"`
	Intro  string   `json:"intro"`
	Topics []string `json:"topics"`
	Extra  []string `json:"extra"`
	Hidden bool     `json:"hidden,omitempty"`
	Order  int      `json:"order,omitempty"`
}

// Point 是知识点下的一个要点：Text 为内容，Time 为可选的视频时间点（秒），点击可跳转到对应片段。
type Point struct {
	Text string `json:"text"`
	Time int    `json:"t,omitempty"`
}

// UnmarshalJSON 兼容 content.json 里的纯字符串要点。
func (p *Point) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		p.Text, p.Time = s, 0
		return nil
	}
	type alias Point
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*p = Point(a)
	return nil
}

type Topic struct {
	ID          string   `json:"id"`
	Subject     string   `json:"subject"`
	SubjectName string   `json:"subjectName"`
	Name        string   `json:"name"`
	Icon        string   `json:"icon"`
	Featured    bool     `json:"featured"`
	Hot         bool     `json:"hot"`
	Hidden      bool     `json:"hidden,omitempty"`
	Grades      []string `json:"grades"`
	Brief       string   `json:"brief"`
	Points      []Point  `json:"points"`
	Video       string   `json:"video"`
	VideoSource string   `json:"videoSource"`
	BVID        string   `json:"bvid,omitempty"`
	CID         int64    `json:"cid,omitempty"`
	VideoURL    string   `json:"videoUrl,omitempty"`
	VideoTitle  string   `json:"videoTitle,omitempty"`
	VideoAuthor string   `json:"videoAuthor,omitempty"`
	Cover       string   `json:"cover,omitempty"`
	Poster      string   `json:"poster"`
	Duration    int      `json:"duration"`
	Views       int      `json:"views"`
	Order       int      `json:"order"`
}

// BiliEntry 是 tools/fetch-bili.mjs 为每个知识点匹配的哔哩哔哩视频。
type BiliEntry struct {
	BVID     string `json:"bvid"`
	CID      int64  `json:"cid"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Duration int    `json:"duration"`
	Pic      string `json:"pic"`
	URL      string `json:"url"`
	Quality  int    `json:"quality"`
}

type BiliMap struct {
	Topics map[string]BiliEntry `json:"topics"`
}

type Ad struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	TagColor string `json:"tagColor"`
	Video    string `json:"video"`
	Poster   string `json:"poster"`
	Link     string `json:"link"`
	Side     string `json:"side"`
	Subject  string `json:"subject"`
	Hidden   bool   `json:"hidden,omitempty"`
	Order    int    `json:"order,omitempty"`
}

type Quiz struct {
	ID      string   `json:"id"`
	Subject string   `json:"subject"`
	Topic   string   `json:"topic"`
	Stem    string   `json:"stem"`
	Options []string `json:"options"`
	Answer  int      `json:"answer"`
	Explain string   `json:"explain"`
	Hidden  bool     `json:"hidden,omitempty"`
	Order   int      `json:"order,omitempty"`
}

// QuizPublic 是给前端答题用的题目（不含答案）。
type QuizPublic struct {
	ID      string   `json:"id"`
	Subject string   `json:"subject"`
	Topic   string   `json:"topic"`
	Stem    string   `json:"stem"`
	Options []string `json:"options"`
}

type Formula struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Name     string `json:"name"`
	Expr     string `json:"expr"`
	Note     string `json:"note"`
}

type LibraryDoc struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Subject string `json:"subject"`
	File    string `json:"file"`
	Desc    string `json:"desc"`
	VIP     bool   `json:"vip"`
	Hidden  bool   `json:"hidden,omitempty"`
}

type Grade struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Desc string `json:"desc"`
	Icon string `json:"icon"`
}

var gradeDefs = []Grade{
	{ID: "grade1", Name: "高一", Desc: "初高中衔接 · 必修一 / 必修二打基础", Icon: "sprout"},
	{ID: "grade2", Name: "高二", Desc: "选择性必修 · 重难点集中突破", Icon: "leaf"},
	{ID: "grade3", Name: "高三", Desc: "一轮二轮复习 · 体系化冲刺", Icon: "tree"},
	{ID: "gaokao", Name: "高考专题", Desc: "高频专题与真题汇编", Icon: "target"},
}

type Content struct {
	Site     Site         `json:"site"`
	Nav      []NavItem    `json:"nav"`
	Subjects []Subject    `json:"subjects"`
	Topics   []Topic      `json:"topics"`
	Ads      []Ad         `json:"ads"`
	Quizzes  []Quiz       `json:"quizzes"`
	Formulas []Formula    `json:"formulas"`
	Library  []LibraryDoc `json:"library"`

	TopicByID      map[string]*Topic      `json:"-"`
	SubjectByID    map[string]*Subject    `json:"-"`
	QuizByID       map[string]*Quiz       `json:"-"`
	LibraryByID    map[string]*LibraryDoc `json:"-"`
	LibraryContent map[string]string      `json:"-"`
	BiliMap        BiliMap                `json:"-"`
}

// ContentOverlay 是管理后台对内置内容的修改层：每个实体保存完整记录（新建或编辑），
// Deleted 记录已删除项，Order 记录后台调整过的顺序。生效内容 = 内置内容 ⊕ 覆盖层。
type ContentOverlay struct {
	Subjects      map[string]*Subject    `json:"subjects,omitempty"`
	Topics        map[string]*Topic      `json:"topics,omitempty"`
	Quizzes       map[string]*Quiz       `json:"quizzes,omitempty"`
	Formulas      map[string]*Formula    `json:"formulas,omitempty"`
	Library       map[string]*LibraryDoc `json:"library,omitempty"`
	LibraryBodies map[string]string      `json:"libraryBodies,omitempty"`
	Ads           map[string]*Ad         `json:"ads,omitempty"`
	Deleted       map[string]bool        `json:"deleted,omitempty"`
	Order         map[string][]string    `json:"order,omitempty"`
}

func (o *ContentOverlay) init() {
	if o.Subjects == nil {
		o.Subjects = map[string]*Subject{}
	}
	if o.Topics == nil {
		o.Topics = map[string]*Topic{}
	}
	if o.Quizzes == nil {
		o.Quizzes = map[string]*Quiz{}
	}
	if o.Formulas == nil {
		o.Formulas = map[string]*Formula{}
	}
	if o.Library == nil {
		o.Library = map[string]*LibraryDoc{}
	}
	if o.LibraryBodies == nil {
		o.LibraryBodies = map[string]string{}
	}
	if o.Ads == nil {
		o.Ads = map[string]*Ad{}
	}
	if o.Deleted == nil {
		o.Deleted = map[string]bool{}
	}
	if o.Order == nil {
		o.Order = map[string][]string{}
	}
}

// OverlaySnapshot 深拷贝一份覆盖层，供锁外重建内容使用。
func (s *Store) OverlaySnapshot() *ContentOverlay {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.Marshal(s.d.Overlay)
	if err != nil {
		return &ContentOverlay{}
	}
	var cp ContentOverlay
	if err := json.Unmarshal(raw, &cp); err != nil {
		return &ContentOverlay{}
	}
	cp.init()
	return &cp
}

// loadBase 读取内置的 content.json / bili-map.json / 资料正文，得到未经后台修改的原始内容。
func loadBase(fsys embed.FS) (*Content, error) {
	raw, err := fsys.ReadFile("content/content.json")
	if err != nil {
		return nil, fmt.Errorf("read content.json: %w", err)
	}
	var c Content
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("parse content.json: %w", err)
	}
	var biliMap BiliMap
	if raw, err := fsys.ReadFile("content/bili-map.json"); err == nil {
		if err := json.Unmarshal(raw, &biliMap); err != nil {
			return nil, fmt.Errorf("parse bili-map.json: %w", err)
		}
	}
	c.BiliMap = biliMap
	c.LibraryContent = map[string]string{}
	// 原始内容也建好索引：后台用 s.base.TopicByID 等判断「是否内置内容」并提供恢复原始版本的对照
	c.TopicByID = make(map[string]*Topic, len(c.Topics))
	c.SubjectByID = make(map[string]*Subject, len(c.Subjects))
	c.QuizByID = make(map[string]*Quiz, len(c.Quizzes))
	c.LibraryByID = make(map[string]*LibraryDoc, len(c.Library))
	for i := range c.Subjects {
		c.SubjectByID[c.Subjects[i].ID] = &c.Subjects[i]
	}
	for i := range c.Topics {
		c.TopicByID[c.Topics[i].ID] = &c.Topics[i]
	}
	for i := range c.Quizzes {
		c.QuizByID[c.Quizzes[i].ID] = &c.Quizzes[i]
	}
	for i := range c.Library {
		d := &c.Library[i]
		c.LibraryByID[d.ID] = d
		if body, err := fsys.ReadFile("content/" + d.File); err == nil {
			c.LibraryContent[d.ID] = string(body)
		}
	}
	if len(c.Subjects) == 0 || len(c.Topics) == 0 {
		return nil, fmt.Errorf("content.json is empty")
	}
	return &c, nil
}

func cloneJSON[T any](v T) T {
	raw, _ := json.Marshal(v)
	var out T
	_ = json.Unmarshal(raw, &out)
	return out
}

// applyOverlay 把某一类实体的覆盖层套到内置列表上：已删除的剔除、有覆盖的替换、新建的追加，最后按 Order 排序。
func applyOverlay[T any](list []T, over map[string]*T, deleted map[string]bool, prefix string, order []string, idOf func(*T) string) []T {
	out := make([]T, 0, len(list)+len(over))
	seen := map[string]bool{}
	for i := range list {
		id := idOf(&list[i])
		seen[id] = true
		if deleted[prefix+":"+id] {
			continue
		}
		if o, ok := over[id]; ok && o != nil {
			out = append(out, *o)
		} else {
			out = append(out, list[i])
		}
	}
	ids := make([]string, 0, len(over))
	for id := range over {
		if !seen[id] && !deleted[prefix+":"+id] && over[id] != nil {
			ids = append(ids, id)
		}
	}
	sortStrings(ids)
	for _, id := range ids {
		out = append(out, *over[id])
	}
	if len(order) > 0 {
		pos := map[string]int{}
		for i, id := range order {
			pos[id] = i
		}
		idx := make([]int, len(out))
		for i := range out {
			idx[i] = len(order)
			if p, ok := pos[idOf(&out[i])]; ok {
				idx[i] = p
			}
		}
		// 稳定插入排序：数据量很小（百级），避免再引一层泛型排序
		for i := 1; i < len(out); i++ {
			for j := i; j > 0 && idx[j] < idx[j-1]; j-- {
				idx[j], idx[j-1] = idx[j-1], idx[j]
				out[j], out[j-1] = out[j-1], out[j]
			}
		}
	}
	return out
}

func sortStrings(list []string) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j] < list[j-1]; j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
}

// buildContent 生成「当前生效内容」：原始内容套上后台覆盖层，再建立索引与 B 站视频映射。
func buildContent(base *Content, ov *ContentOverlay, bili *BiliService, site Site) *Content {
	c := &Content{
		Site: site, Nav: base.Nav, BiliMap: base.BiliMap,
		LibraryContent: map[string]string{},
	}
	c.Subjects = applyOverlay(base.Subjects, ov.Subjects, ov.Deleted, "subject", ov.Order["subjects"], func(s *Subject) string { return s.ID })
	c.Topics = applyOverlay(base.Topics, ov.Topics, ov.Deleted, "topic", nil, func(t *Topic) string { return t.ID })
	c.Quizzes = applyOverlay(base.Quizzes, ov.Quizzes, ov.Deleted, "quiz", ov.Order["quizzes"], func(q *Quiz) string { return q.ID })
	c.Formulas = applyOverlay(base.Formulas, ov.Formulas, ov.Deleted, "formula", ov.Order["formulas"], func(f *Formula) string { return f.ID })
	c.Library = applyOverlay(base.Library, ov.Library, ov.Deleted, "doc", ov.Order["library"], func(d *LibraryDoc) string { return d.ID })
	c.Ads = applyOverlay(base.Ads, ov.Ads, ov.Deleted, "ad", ov.Order["ads"], func(a *Ad) string { return a.ID })

	c.TopicByID = make(map[string]*Topic, len(c.Topics))
	c.SubjectByID = make(map[string]*Subject, len(c.Subjects))
	c.QuizByID = make(map[string]*Quiz, len(c.Quizzes))
	c.LibraryByID = make(map[string]*LibraryDoc, len(c.Library))

	for i := range c.Subjects {
		s := &c.Subjects[i]
		c.SubjectByID[s.ID] = s
	}
	for i := range c.Topics {
		t := &c.Topics[i]
		if sub, ok := c.SubjectByID[t.Subject]; ok {
			t.SubjectName = sub.Name
		}
		t.VideoSource = "local"
		bvid := t.BVID
		// 后台未单独绑定视频时，使用 tools/fetch-bili.mjs 的匹配结果
		if bvid == "" {
			if e, ok := c.BiliMap.Topics[t.ID]; ok && e.BVID != "" {
				t.BVID = e.BVID
				t.CID = e.CID
				t.VideoURL = e.URL
				t.VideoTitle = e.Title
				t.VideoAuthor = e.Author
				t.Cover = e.Pic
				if e.Duration > 0 {
					t.Duration = e.Duration
				}
				bvid = e.BVID
			}
		}
		if bvid != "" {
			t.Video = "/api/stream/bili/" + bvid
			t.VideoSource = "bilibili"
			if t.VideoURL == "" {
				t.VideoURL = "https://www.bilibili.com/video/" + bvid
			}
			// B 站封面有防盗链，统一走本站 /api/bili/cover/{bvid} 代理
			t.Poster = "/api/bili/cover/" + bvid
			if t.CID > 0 {
				bili.SetKnownCID(bvid, t.CID)
			}
			if t.Cover != "" {
				bili.SetCoverURL(bvid, t.Cover)
			}
		} else {
			t.CID = 0
		}
		if t.Poster == "" {
			// v=2：封面样式更新后的缓存版本号，确保浏览器立即拿到新封面
			t.Poster = fmt.Sprintf("/poster/%s.svg?v=2", t.Subject)
		}
		if t.Points == nil {
			t.Points = []Point{}
		}
		c.TopicByID[t.ID] = t
	}
	for i := range c.Quizzes {
		q := &c.Quizzes[i]
		c.QuizByID[q.ID] = q
	}
	for i := range c.Library {
		d := &c.Library[i]
		c.LibraryByID[d.ID] = d
		if body, ok := ov.LibraryBodies[d.ID]; ok {
			c.LibraryContent[d.ID] = body
		} else if body, ok := base.LibraryContent[d.ID]; ok {
			c.LibraryContent[d.ID] = body
		}
	}
	return c
}

func containsString(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// subjectTopics 返回学科下全部可见知识点（主词条 + 拓展词条），按原顺序。
func (c *Content) subjectTopics(sub *Subject) []*Topic {
	out := make([]*Topic, 0, len(sub.Topics)+len(sub.Extra))
	for _, id := range append(append([]string{}, sub.Topics...), sub.Extra...) {
		if t, ok := c.TopicByID[id]; ok && !t.Hidden {
			out = append(out, t)
		}
	}
	return out
}

func (c *Content) topicQuizzes(topicID string, limit int) []QuizPublic {
	out := []QuizPublic{}
	for _, q := range c.Quizzes {
		if q.Hidden || (topicID != "" && q.Topic != topicID) {
			continue
		}
		out = append(out, QuizPublic{ID: q.ID, Subject: q.Subject, Topic: q.Topic, Stem: q.Stem, Options: q.Options})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

func (c *Content) visibleSubjects() []Subject {
	out := []Subject{}
	for _, s := range c.Subjects {
		if !s.Hidden {
			out = append(out, s)
		}
	}
	return out
}

func (c *Content) visibleAds() []Ad {
	out := []Ad{}
	for _, a := range c.Ads {
		if !a.Hidden {
			out = append(out, a)
		}
	}
	return out
}

func (c *Content) visibleTopics() []*Topic {
	out := []*Topic{}
	for i := range c.Topics {
		if !c.Topics[i].Hidden {
			out = append(out, &c.Topics[i])
		}
	}
	return out
}
