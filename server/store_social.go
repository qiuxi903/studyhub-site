package main

import (
	"sort"
	"strings"
	"time"
)

// 本文件：收藏 / 学习笔记 / 要点掌握 / 错题本 / 评论 / 答题 / 番茄钟 / 学习统计 / 站内信 / 反馈举报。
// 所有方法自行加锁；需要同时改多个集合时在同一个锁内完成。

// ---- 收藏 ----

func (s *Store) ListFavorites(userID string) []Favorite {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append([]Favorite{}, s.d.Favorites[userID]...)
	sort.Slice(out, func(i, j int) bool { return out[i].AddedAt.After(out[j].AddedAt) })
	return out
}

func (s *Store) IsFavorite(userID, topicID string) bool {
	if userID == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.d.Favorites[userID] {
		if f.TopicID == topicID {
			return true
		}
	}
	return false
}

// AddFavorite 收藏知识点（可指定收藏夹）；已收藏则只更新收藏夹。返回是否为新增。
func (s *Store) AddFavorite(userID, topicID, folder string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.d.Favorites[userID] {
		if s.d.Favorites[userID][i].TopicID == topicID {
			if folder != "" {
				s.d.Favorites[userID][i].Folder = clip(strings.TrimSpace(folder), 20)
			}
			s.putFavorite(userID, s.d.Favorites[userID][i])
			return false, nil
		}
	}
	now := time.Now()
	s.d.Favorites[userID] = append(s.d.Favorites[userID], Favorite{TopicID: topicID, AddedAt: now, Folder: clip(strings.TrimSpace(folder), 20)})
	s.markActivity(userID, now)
	s.putFavorite(userID, s.d.Favorites[userID][len(s.d.Favorites[userID])-1])
	s.putActivity(userID, dayKey(now))
	return true, nil
}

func (s *Store) RemoveFavorite(userID, topicID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.d.Favorites[userID]
	out := list[:0]
	for _, f := range list {
		if f.TopicID != topicID {
			out = append(out, f)
		}
	}
	s.d.Favorites[userID] = out
	s.delRow("favorites", userID, topicID)
}

func (s *Store) RemoveFavorites(userID string, ids []string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	set := map[string]bool{}
	for _, id := range ids {
		set[id] = true
	}
	n := 0
	list := s.d.Favorites[userID]
	out := list[:0]
	removed := []docKey{}
	for _, f := range list {
		if set[f.TopicID] {
			n++
			removed = append(removed, docKey{coll: "favorites", id: userID, sub: f.TopicID})
			continue
		}
		out = append(out, f)
	}
	s.d.Favorites[userID] = out
	s.delRows(removed)
	return n
}

func (s *Store) UpdateFavorite(userID, topicID string, folder, note *string) (*Favorite, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.d.Favorites[userID] {
		f := &s.d.Favorites[userID][i]
		if f.TopicID == topicID {
			if folder != nil {
				f.Folder = clip(strings.TrimSpace(*folder), 20)
			}
			if note != nil {
				f.Note = clip(strings.TrimSpace(*note), 200)
			}
			cp := *f
			s.putFavorite(userID, cp)
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

// MergeFavorites 把未登录时存在本机的收藏并入云端，返回新增条数。
func (s *Store) MergeFavorites(userID string, items []Favorite) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	added := 0
	now := time.Now()
	for _, it := range items {
		if it.TopicID == "" {
			continue
		}
		dup := false
		for _, f := range s.d.Favorites[userID] {
			if f.TopicID == it.TopicID {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		at := it.AddedAt
		if at.IsZero() || at.After(now) {
			at = now
		}
		s.d.Favorites[userID] = append(s.d.Favorites[userID], Favorite{TopicID: it.TopicID, AddedAt: at, Folder: clip(strings.TrimSpace(it.Folder), 20)})
		s.putFavorite(userID, s.d.Favorites[userID][len(s.d.Favorites[userID])-1])
		added++
	}
	return added, nil
}

// FavoriteCount 统计某知识点被多少用户收藏。
func (s *Store) FavoriteCount(topicID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, list := range s.d.Favorites {
		for _, f := range list {
			if f.TopicID == topicID {
				n++
			}
		}
	}
	return n
}

// ---- 播放进度 ----

func (s *Store) UpsertHistory(userID, topicID string, position, duration float64) (*HistoryItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.History[userID] == nil {
		s.d.History[userID] = map[string]*HistoryItem{}
	}
	now := time.Now()
	item := &HistoryItem{TopicID: topicID, Position: position, Duration: duration, UpdatedAt: now}
	s.d.History[userID][topicID] = item
	s.markActivity(userID, now)
	s.putHistory(userID, topicID, item)
	s.putActivity(userID, dayKey(now))
	cp := *item
	return &cp, nil
}

func (s *Store) GetHistory(userID, topicID string) *HistoryItem {
	if userID == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if m, ok := s.d.History[userID]; ok {
		if h, ok := m[topicID]; ok {
			cp := *h
			return &cp
		}
	}
	return nil
}

func (s *Store) ListHistory(userID string) []HistoryItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []HistoryItem{}
	for _, h := range s.d.History[userID] {
		out = append(out, *h)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out
}

// ClearHistory 清空观看历史（ids 为空 = 全部），返回清除条数。
func (s *Store) ClearHistory(userID string, ids []string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.History[userID]
	n := len(m)
	if len(ids) == 0 {
		delete(s.d.History, userID)
		s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'history' AND id = ?`, userID)
	} else {
		n = 0
		removed := []docKey{}
		for _, id := range ids {
			if _, ok := m[id]; ok {
				delete(m, id)
				n++
				removed = append(removed, docKey{coll: "history", id: userID, sub: id})
			}
		}
		s.delRows(removed)
	}
	return n
}

// ---- 学习笔记 ----

func (s *Store) GetNote(userID, topicID string) *Note {
	if userID == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if n, ok := s.d.Notes[userID][topicID]; ok {
		cp := *n
		return &cp
	}
	return nil
}

type NoteItem struct {
	TopicID   string    `json:"topicId"`
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ListNotes 返回用户写过的全部笔记（按更新时间倒序）。
func (s *Store) ListNotes(userID string) []NoteItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []NoteItem{}
	for id, n := range s.d.Notes[userID] {
		if n != nil && n.Content != "" {
			out = append(out, NoteItem{TopicID: id, Content: n.Content, UpdatedAt: n.UpdatedAt})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out
}

func (s *Store) SaveNote(userID, topicID, content string) (*Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.Notes[userID] == nil {
		s.d.Notes[userID] = map[string]*Note{}
	}
	if strings.TrimSpace(content) == "" {
		delete(s.d.Notes[userID], topicID)
		s.delRow("notes", userID, topicID)
		return nil, nil
	}
	n := &Note{Content: strings.TrimSpace(content), UpdatedAt: time.Now()}
	s.d.Notes[userID][topicID] = n
	s.markActivity(userID, n.UpdatedAt)
	s.putNote(userID, topicID, n)
	s.putActivity(userID, dayKey(n.UpdatedAt))
	cp := *n
	return &cp, nil
}

// ---- 要点掌握 ----

func (s *Store) GetMastery(userID, topicID string) []int {
	if userID == "" {
		return []int{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]int{}, s.d.Mastery[userID][topicID]...)
}

func (s *Store) SaveMastery(userID, topicID string, indices []int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.Mastery[userID] == nil {
		s.d.Mastery[userID] = map[string][]int{}
	}
	clean := []int{}
	seen := map[int]bool{}
	for _, i := range indices {
		if i >= 0 && i < 200 && !seen[i] {
			seen[i] = true
			clean = append(clean, i)
		}
	}
	sort.Ints(clean)
	s.d.Mastery[userID][topicID] = clean
	now := time.Now()
	s.markActivity(userID, now)
	s.putMastery(userID, topicID, clean)
	s.putActivity(userID, dayKey(now))
	return nil
}

// ---- 错题本 ----

// AddWrong 把答错的题目加入错题本（再次答错会累加次数并取消「已掌握」）。
func (s *Store) AddWrong(userID string, ids []string, choices map[string]int) int {
	if len(ids) == 0 {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.WrongBook[userID] == nil {
		s.d.WrongBook[userID] = map[string]*WrongEntry{}
	}
	now := time.Now()
	added := 0
	for _, id := range ids {
		e := s.d.WrongBook[userID][id]
		if e == nil {
			e = &WrongEntry{AddedAt: now}
			s.d.WrongBook[userID][id] = e
			added++
		}
		e.WrongCount++
		e.LastChoice = choices[id]
		e.Mastered = false
		e.MasteredAt = time.Time{}
		e.UpdatedAt = now
		s.putWrong(userID, id, e)
	}
	return added
}

// ResolveWrong 把重练答对的题目标记为已掌握。
func (s *Store) ResolveWrong(userID string, ids []string) int {
	if len(ids) == 0 {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	now := time.Now()
	for _, id := range ids {
		if e := s.d.WrongBook[userID][id]; e != nil && !e.Mastered {
			e.Mastered = true
			e.MasteredAt = now
			e.UpdatedAt = now
			s.putWrong(userID, id, e)
			n++
		}
	}
	return n
}

// MergeWrong 把未登录时存在本机的错题并入云端。
func (s *Store) MergeWrong(userID string, counts map[string]int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.WrongBook[userID] == nil {
		s.d.WrongBook[userID] = map[string]*WrongEntry{}
	}
	now := time.Now()
	added := 0
	for id, n := range counts {
		if id == "" || n <= 0 {
			continue
		}
		if e := s.d.WrongBook[userID][id]; e == nil {
			e = &WrongEntry{AddedAt: now, UpdatedAt: now, WrongCount: n}
			s.d.WrongBook[userID][id] = e
			s.putWrong(userID, id, e)
			added++
		}
	}
	return added
}

// RemoveWrong 移出错题本；ids 为空表示全部移出（含已掌握）。
func (s *Store) RemoveWrong(userID string, ids []string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.WrongBook[userID]
	n := 0
	if len(ids) == 0 {
		n = len(m)
		delete(s.d.WrongBook, userID)
		s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'wrong' AND id = ?`, userID)
	} else {
		removed := []docKey{}
		for _, id := range ids {
			if _, ok := m[id]; ok {
				delete(m, id)
				n++
				removed = append(removed, docKey{coll: "wrong", id: userID, sub: id})
			}
		}
		s.delRows(removed)
	}
	return n
}

func (s *Store) ListWrong(userID string) map[string]WrongEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]WrongEntry{}
	for id, e := range s.d.WrongBook[userID] {
		out[id] = *e
	}
	return out
}

// ---- 评论 ----

// visibleLocked 判断评论对 viewer 是否可见：已删除的仅在还有存活回复时保留占位；
// 被管理员隐藏的仅管理员可见；待审核的仅作者本人与管理员可见。
func (s *Store) visibleLocked(c *Comment, viewerID string, isAdmin bool) bool {
	switch c.Status {
	case "deleted":
		for _, x := range s.d.Comments {
			if x.ParentID == c.ID && x.Status != "deleted" {
				return true
			}
		}
		return false
	case "hidden":
		return isAdmin
	case "pending":
		return isAdmin || (viewerID != "" && c.UserID == viewerID)
	}
	return true
}

func commentVisible(c *Comment, viewerID string, isAdmin bool) bool {
	switch c.Status {
	case "deleted":
		return false
	case "hidden":
		return isAdmin
	case "pending":
		return isAdmin || (viewerID != "" && c.UserID == viewerID)
	}
	return true
}

func commentLikes(c *Comment) int {
	return c.Likes + len(c.LikedBy)
}

// commentView 输出给前端的评论（不带点赞用户表）。
func commentView(c *Comment, viewerID string) *Comment {
	cp := *c
	cp.Likes = commentLikes(c)
	cp.Liked = viewerID != "" && c.LikedBy[viewerID]
	cp.LikedBy = nil
	cp.Replies = nil
	return &cp
}

const replyPreview = 2

// visibleRepliesLocked 返回 root 这条顶层评论下、对 viewer 可见的全部回复（时间正序）。
// 已删除但仍有回复的回复保留为占位，保证楼中楼不断链。
func (s *Store) visibleRepliesLocked(topicID, rootID, viewerID string, isAdmin bool) []*Comment {
	children := map[string]int{}
	for _, r := range s.d.Comments {
		if r.TopicID == topicID && r.RootID == rootID && r.ParentID != "" && r.Status != "deleted" {
			children[r.ParentID]++
		}
	}
	out := []*Comment{}
	for _, r := range s.d.Comments {
		if r.TopicID != topicID || r.RootID != rootID || r.ParentID == "" {
			continue
		}
		ok := true
		switch r.Status {
		case "deleted":
			ok = children[r.ID] > 0
		case "hidden":
			ok = isAdmin
		case "pending":
			ok = isAdmin || (viewerID != "" && r.UserID == viewerID)
		}
		if ok {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

// FindComment 按 ID 查评论（不含点赞用户表）。
func (s *Store) FindComment(id string) *Comment {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c := s.findCommentLocked(id); c != nil {
		return commentView(c, "")
	}
	return nil
}

// HasReport 判断某用户是否已举报过某条评论。
func (s *Store) HasReport(userID, targetID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.d.Reports {
		if r.UserID == userID && r.TargetID == targetID {
			return true
		}
	}
	return false
}

func (s *Store) findCommentLocked(id string) *Comment {
	for _, c := range s.d.Comments {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// ListComments 返回某知识点下的顶层评论（带回复预览与可见回复数）。sortKey=hot|new。
func (s *Store) ListComments(topicID, viewerID string, isAdmin bool, sortKey string, page, size int) ([]*Comment, int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := []*Comment{}
	for _, c := range s.d.Comments {
		if c.TopicID != topicID || c.ParentID != "" {
			continue
		}
		if c.Status == "deleted" {
			// 已删除的顶层评论：仅当还有可见回复时保留占位
			if len(s.visibleRepliesLocked(topicID, c.ID, viewerID, isAdmin)) == 0 {
				continue
			}
		} else if !s.visibleLocked(c, viewerID, isAdmin) {
			continue
		}
		all = append(all, c)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Pinned != all[j].Pinned {
			return all[i].Pinned
		}
		if sortKey == "new" {
			return all[i].CreatedAt.After(all[j].CreatedAt)
		}
		li, lj := commentLikes(all[i]), commentLikes(all[j])
		if li != lj {
			return li > lj
		}
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	total := len(all)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	out := []*Comment{}
	for _, c := range all[start:end] {
		v := commentView(c, viewerID)
		replies := s.visibleRepliesLocked(topicID, c.ID, viewerID, isAdmin)
		v.ReplyCount = len(replies)
		if len(replies) > replyPreview {
			replies = replies[:replyPreview]
		}
		v.Replies = replies
		out = append(out, v)
	}
	return out, total, end < total
}

// ListReplies 返回某条顶层评论下的全部回复（分页、时间正序）。
func (s *Store) ListReplies(rootID, viewerID string, isAdmin bool, page, size int) ([]*Comment, int, bool, *Comment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	root := s.findCommentLocked(rootID)
	if root == nil || root.ParentID != "" {
		return nil, 0, false, nil
	}
	replies := s.visibleRepliesLocked(root.TopicID, root.ID, viewerID, isAdmin)
	total := len(replies)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	out := []*Comment{}
	for _, r := range replies[start:end] {
		v := commentView(r, viewerID)
		if r.ParentID != root.ID {
			if p := s.findCommentLocked(r.ParentID); p != nil && p.Status != "deleted" {
				v.ReplyTo = &ReplyRef{ID: p.ID, Nickname: p.Nickname}
			}
		}
		out = append(out, v)
	}
	return out, total, end < total, commentView(root, viewerID)
}

// AddComment 发表评论或回复。pending=true 时进入「待审核」。
func (s *Store) AddComment(topicID string, author *PublicUser, content, parentID string, pending bool) (*Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	status := ""
	if pending {
		status = "pending"
	}
	rootID := ""
	var parent *Comment
	if parentID != "" {
		parent = s.findCommentLocked(parentID)
		if parent == nil || parent.TopicID != topicID || parent.Status != "" {
			return nil, ErrNotFound
		}
		rootID = parent.ID
		if parent.ParentID != "" {
			rootID = parent.RootID
		}
	}
	now := time.Now()
	c := &Comment{
		ID: newID("c_"), TopicID: topicID, ParentID: parentID, RootID: rootID,
		UserID: author.ID, Nickname: author.Nickname, UserColor: author.AvatarColor, UserIcon: author.AvatarIcon,
		Role: author.Role, VIP: author.VIPActive, Content: content, CreatedAt: now, LikedBy: map[string]bool{}, Status: status,
	}
	s.d.Comments = append(s.d.Comments, c)
	day := dayKey(now)
	s.dayStat(day).Comments++
	s.markActivity(author.ID, now)
	s.putComment(c)
	s.putDay(day)
	s.putActivity(author.ID, day)
	if parent != nil && parent.UserID != "" && parent.UserID != author.ID {
		s.addMessageLocked(&Message{
			UserID: parent.UserID, Type: "reply", Key: "reply:" + c.ID,
			Title: author.Nickname + " 回复了你的评论", Content: clip(content, 80),
			Link: "/topic/" + topicID + "?c=" + rootID + "#c-" + c.ID,
		})
		s.putMessage(s.d.Messages[len(s.d.Messages)-1])
	}
	return commentView(c, author.ID), nil
}

// UpdateComment 作者本人修改评论内容。
func (s *Store) UpdateComment(id, userID, content string) (*Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.findCommentLocked(id)
	if c == nil {
		return nil, ErrNotFound
	}
	if c.UserID != userID {
		return nil, ErrSelfTarget
	}
	c.Content = content
	c.EditedAt = time.Now()
	s.putComment(c)
	return commentView(c, userID), nil
}

// DeleteComment 删除评论（本人或管理员）：软删除，有回复的保留占位。
func (s *Store) DeleteComment(id, userID string, isAdmin bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.findCommentLocked(id)
	if c == nil {
		return ErrNotFound
	}
	if !isAdmin && c.UserID != userID {
		return ErrSelfTarget
	}
	c.Status = "deleted"
	c.Content = ""
	c.Pinned = false
	s.putComment(c)
	return nil
}

// SetCommentStatus 管理员设置评论状态：normal（通过/取消隐藏）、hidden（隐藏）、deleted。
func (s *Store) SetCommentStatus(id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.findCommentLocked(id)
	if c == nil {
		return ErrNotFound
	}
	switch status {
	case "normal":
		c.Status = ""
	case "hidden":
		c.Status = "hidden"
	case "deleted":
		c.Status = "deleted"
		c.Content = ""
		c.Pinned = false
	default:
		return ErrInvalidInput
	}
	s.putComment(c)
	return nil
}

// AdminDeleteComment 管理员彻底删除评论及其全部下级回复。
func (s *Store) AdminDeleteComment(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.findCommentLocked(id) == nil {
		return 0
	}
	doomed := map[string]bool{id: true}
	for changed := true; changed; {
		changed = false
		for _, x := range s.d.Comments {
			if !doomed[x.ID] && doomed[x.ParentID] {
				doomed[x.ID] = true
				changed = true
			}
		}
	}
	keep := s.d.Comments[:0]
	removed := []docKey{}
	for _, x := range s.d.Comments {
		if !doomed[x.ID] {
			keep = append(keep, x)
		} else {
			removed = append(removed, docKey{coll: "comments", id: x.ID})
		}
	}
	s.d.Comments = keep
	s.delRows(removed)
	return len(doomed)
}

func (s *Store) PinComment(id string, pinned bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.findCommentLocked(id)
	if c == nil {
		return ErrNotFound
	}
	if c.ParentID != "" {
		return ErrInvalidInput
	}
	c.Pinned = pinned
	s.putComment(c)
	return nil
}

func (s *Store) ToggleCommentLike(id string, viewer *PublicUser) (int, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.findCommentLocked(id)
	if c == nil || c.Status == "deleted" {
		return 0, false, ErrNotFound
	}
	if c.LikedBy == nil {
		c.LikedBy = map[string]bool{}
	}
	if c.LikedBy[viewer.ID] {
		delete(c.LikedBy, viewer.ID)
		s.putComment(c)
		return commentLikes(c), false, nil
	}
	c.LikedBy[viewer.ID] = true
	if c.UserID != "" && c.UserID != viewer.ID && !s.hasMessageKeyLocked("like:"+c.ID+":"+viewer.ID) {
		link := "/topic/" + c.TopicID + "#c=" + c.ID
		if c.RootID != "" {
			link = "/topic/" + c.TopicID + "?c=" + c.RootID + "#c=" + c.ID
		}
		s.addMessageLocked(&Message{
			UserID: c.UserID, Type: "like", Key: "like:" + c.ID + ":" + viewer.ID,
			Title: viewer.Nickname + " 赞了你的评论", Content: clip(c.Content, 80), Link: link,
		})
		s.putMessage(s.d.Messages[len(s.d.Messages)-1])
	}
	s.putComment(c)
	return commentLikes(c), true, nil
}

// TopicCommentCount 统计知识点下对普通访客可见的评论 + 回复总数。
func (s *Store) TopicCommentCount(topicID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, c := range s.d.Comments {
		if c.TopicID == topicID && s.visibleLocked(c, "", false) {
			n++
		}
	}
	return n
}

// MyComments 我发表的全部评论（含待审核），时间倒序。
func (s *Store) MyComments(userID string, page, size int) ([]*Comment, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := []*Comment{}
	for i := len(s.d.Comments) - 1; i >= 0; i-- {
		c := s.d.Comments[i]
		if c.UserID == userID {
			all = append(all, commentView(c, userID))
		}
	}
	total := len(all)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	return all[start:end], total
}

// AdminComments 后台评论列表：跨知识点，支持关键词 / 状态 / 知识点过滤。
func (s *Store) AdminComments(q, status, topicID string, page, size int) ([]*Comment, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	q = strings.ToLower(strings.TrimSpace(q))
	all := []*Comment{}
	for i := len(s.d.Comments) - 1; i >= 0; i-- {
		c := s.d.Comments[i]
		cs := c.Status
		if cs == "" {
			cs = "normal"
		}
		if status != "" && status != "all" && cs != status {
			continue
		}
		if topicID != "" && c.TopicID != topicID {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(c.Content+" "+c.Nickname+" "+c.ID), q) {
			continue
		}
		all = append(all, commentView(c, ""))
	}
	total := len(all)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	return all[start:end], total
}

// ---- 答题记录 ----

func (s *Store) AddQuizAttempt(userID, subject string, total, correct int) *QuizAttempt {
	s.mu.Lock()
	defer s.mu.Unlock()
	score := 0
	if total > 0 {
		score = correct * 100 / total
	}
	now := time.Now()
	a := QuizAttempt{ID: newID("q_"), UserID: userID, Subject: subject, Total: total, Correct: correct, Score: score, CreatedAt: now}
	s.d.QuizAttempts = append(s.d.QuizAttempts, a)
	day := dayKey(now)
	s.dayStat(day).QuizAttempts++
	s.markActivity(userID, now)
	s.putAttempt(a)
	s.putDay(day)
	s.putActivity(userID, day)
	return &a
}

func (s *Store) ListQuizAttempts(userID string) []QuizAttempt {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []QuizAttempt{}
	for i := len(s.d.QuizAttempts) - 1; i >= 0; i-- {
		if s.d.QuizAttempts[i].UserID == userID {
			out = append(out, s.d.QuizAttempts[i])
		}
	}
	return out
}

// ---- 下载记录 ----

func (s *Store) AddDownload(userID, docID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	d := Download{ID: newID("d_"), UserID: userID, DocID: docID, CreatedAt: now}
	s.d.Downloads = append(s.d.Downloads, d)
	day := dayKey(now)
	s.dayStat(day).Downloads++
	if userID != "" {
		s.markActivity(userID, now)
		s.putActivity(userID, day)
	}
	s.putDownload(d)
	s.putDay(day)
}

func (s *Store) ListDownloads(userID string) []Download {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Download{}
	for i := len(s.d.Downloads) - 1; i >= 0; i-- {
		if s.d.Downloads[i].UserID == userID {
			out = append(out, s.d.Downloads[i])
		}
	}
	return out
}

func (s *Store) DownloadCount(docID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, d := range s.d.Downloads {
		if d.DocID == docID {
			n++
		}
	}
	return n
}

// ---- 广告统计 ----

func (s *Store) AdImpression(adID string) *AdStat {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.d.AdStats[adID]
	if !ok {
		st = &AdStat{ID: adID}
		s.d.AdStats[adID] = st
	}
	st.Impressions++
	cp := *st
	s.putAdStat(st)
	return &cp
}

func (s *Store) AdClick(adID string) *AdStat {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.d.AdStats[adID]
	if !ok {
		st = &AdStat{ID: adID}
		s.d.AdStats[adID] = st
	}
	st.Clicks++
	cp := *st
	s.putAdStat(st)
	return &cp
}

// ---- 播放量 ----

func (s *Store) IncrViews(topicID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.TopicViews[topicID]++
	day := dayKey(time.Now())
	s.dayStat(day).Views++
	s.putTopicView(topicID, s.d.TopicViews[topicID])
	s.putDay(day)
	return s.d.TopicViews[topicID]
}

func (s *Store) Views(topicID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.TopicViews[topicID]
}

// ---- 番茄钟 ----

// AddPomo 记录一次完成的专注（只记专注阶段，1~240 分钟）。
func (s *Store) AddPomo(userID string, minutes int, startedAt, endedAt time.Time, source string) (*PomoSession, error) {
	if minutes < 1 {
		minutes = 1
	}
	if minutes > 240 {
		minutes = 240
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if endedAt.IsZero() || endedAt.After(time.Now().Add(time.Hour)) {
		endedAt = time.Now()
	}
	if startedAt.IsZero() || startedAt.After(endedAt) {
		startedAt = endedAt.Add(-time.Duration(minutes) * time.Minute)
	}
	p := &PomoSession{ID: newID("p_"), UserID: userID, Minutes: minutes, StartedAt: startedAt, EndedAt: endedAt, Source: source}
	s.d.Pomo = append(s.d.Pomo, p)
	day := dayKey(endedAt)
	s.dayStat(day).PomoMinutes += minutes
	s.markActivity(userID, endedAt)
	s.putPomo(p)
	s.putDay(day)
	s.putActivity(userID, day)
	cp := *p
	return &cp, nil
}

// ---- 汇总统计 ----

type userStats struct {
	FocusMinutes    int `json:"focusMinutes"`
	PomoCount       int `json:"pomoCount"`
	Streak          int `json:"streak"`
	ActiveDays      int `json:"activeDays"`
	Favorites       int `json:"favorites"`
	Comments        int `json:"comments"`
	QuizAttempts    int `json:"quizAttempts"`
	AvgScore        int `json:"avgScore"`
	VideosWatched   int `json:"videosWatched"`
	VideosCompleted int `json:"videosCompleted"`
	Wrongbook       int `json:"wrongbook"`
	Notes           int `json:"notes"`
	Mastered        int `json:"mastered"`
}

func streakOf(m map[string]int) int {
	if len(m) == 0 {
		return 0
	}
	now := time.Now()
	day := dayKey(now)
	if m[day] == 0 {
		// 今天还没活跃：连续天数统计到昨天为止
		y, err := time.ParseInLocation("2006-01-02", day, time.Local)
		if err != nil {
			return 0
		}
		day = dayKey(y.AddDate(0, 0, -1))
	}
	n := 0
	for {
		if m[day] == 0 {
			break
		}
		n++
		t, err := time.ParseInLocation("2006-01-02", day, time.Local)
		if err != nil {
			break
		}
		day = dayKey(t.AddDate(0, 0, -1))
	}
	return n
}

// allStatsLocked 一次性汇总每个用户的学习数据（供后台列表与详情复用）。
func (s *Store) allStatsLocked() map[string]*userStats {
	st := map[string]*userStats{}
	get := func(uid string) *userStats {
		if uid == "" {
			return nil
		}
		if x, ok := st[uid]; ok {
			return x
		}
		x := &userStats{}
		st[uid] = x
		return x
	}
	for _, p := range s.d.Pomo {
		if x := get(p.UserID); x != nil {
			x.FocusMinutes += p.Minutes
			x.PomoCount++
		}
	}
	for uid, m := range s.d.Activity {
		if x := get(uid); x != nil {
			x.Streak = streakOf(m)
			x.ActiveDays = len(m)
		}
	}
	for uid, list := range s.d.Favorites {
		if x := get(uid); x != nil {
			x.Favorites = len(list)
		}
	}
	for _, c := range s.d.Comments {
		if x := get(c.UserID); x != nil && c.Status != "deleted" {
			x.Comments++
		}
	}
	sum := map[string]int{}
	for _, a := range s.d.QuizAttempts {
		if x := get(a.UserID); x != nil {
			x.QuizAttempts++
			sum[a.UserID] += a.Score
		}
	}
	for uid, total := range sum {
		st[uid].AvgScore = total / st[uid].QuizAttempts
	}
	for uid, m := range s.d.History {
		if x := get(uid); x != nil {
			x.VideosWatched = len(m)
			for _, h := range m {
				if h.Duration > 0 && h.Position/h.Duration >= 0.95 {
					x.VideosCompleted++
				}
			}
		}
	}
	for uid, m := range s.d.WrongBook {
		if x := get(uid); x != nil {
			for _, e := range m {
				if !e.Mastered {
					x.Wrongbook++
				}
			}
		}
	}
	for uid, m := range s.d.Notes {
		if x := get(uid); x != nil {
			x.Notes = len(m)
		}
	}
	for uid, m := range s.d.Mastery {
		if x := get(uid); x != nil {
			for _, ids := range m {
				x.Mastered += len(ids)
			}
		}
	}
	return st
}

func (s *Store) StatsOf(userID string) userStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	if x, ok := s.allStatsLocked()[userID]; ok {
		return *x
	}
	return userStats{}
}

// RecentUsers 最近注册的 n 个用户。
func (s *Store) RecentUsers(n int) []PublicUser {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]PublicUser, 0, len(s.d.Users))
	for _, u := range s.d.Users {
		list = append(list, publicUser(u))
	}
	sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt.After(list[j].CreatedAt) })
	if len(list) > n {
		list = list[:n]
	}
	return list
}

// UserReport 生成个人学习报告：连续学习、专注时长趋势、答题正确率等。
func (s *Store) UserReport(userID string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.allStatsLocked()[userID]
	if st == nil {
		st = &userStats{}
	}
	now := time.Now()
	today := dayKey(now)
	// 最近 30 天每日专注分钟
	focus := make([]map[string]any, 0, 30)
	idx := map[string]int{}
	for i := 29; i >= 0; i-- {
		day := dayKey(now.AddDate(0, 0, -i))
		idx[day] = len(focus)
		focus = append(focus, map[string]any{"date": day, "minutes": 0})
	}
	todayFocus, weekFocus := 0, 0
	for _, p := range s.d.Pomo {
		if p.UserID != userID {
			continue
		}
		day := dayKey(p.EndedAt)
		if i, ok := idx[day]; ok {
			focus[i]["minutes"] = focus[i]["minutes"].(int) + p.Minutes
			if day == today {
				todayFocus += p.Minutes
			}
			if i >= 23 {
				weekFocus += p.Minutes
			}
		}
	}
	// 最近 14 天活跃次数
	activity := make([]map[string]any, 0, 14)
	m := s.d.Activity[userID]
	for i := 13; i >= 0; i-- {
		day := dayKey(now.AddDate(0, 0, -i))
		activity = append(activity, map[string]any{"date": day, "count": m[day]})
	}
	// 分学科答题正确率
	type subj struct {
		Attempts, Correct, Total int
	}
	bySubj := map[string]*subj{}
	for _, a := range s.d.QuizAttempts {
		if a.UserID != userID {
			continue
		}
		x := bySubj[a.Subject]
		if x == nil {
			x = &subj{}
			bySubj[a.Subject] = x
		}
		x.Attempts++
		x.Correct += a.Correct
		x.Total += a.Total
	}
	quiz := make([]map[string]any, 0, len(bySubj))
	for subjID, x := range bySubj {
		rate := 0
		if x.Total > 0 {
			rate = x.Correct * 100 / x.Total
		}
		quiz = append(quiz, map[string]any{"subject": subjID, "attempts": x.Attempts, "correct": x.Correct, "total": x.Total, "rate": rate})
	}
	sort.Slice(quiz, func(i, j int) bool { return quiz[i]["subject"].(string) < quiz[j]["subject"].(string) })
	return map[string]any{
		"streak": st.Streak, "activeDays": st.ActiveDays, "todayActive": m[today] > 0,
		"focusMinutes": st.FocusMinutes, "pomoCount": st.PomoCount, "todayFocus": todayFocus, "weekFocus": weekFocus,
		"focusDays": focus, "activityDays": activity,
		"videosWatched": st.VideosWatched, "videosCompleted": st.VideosCompleted,
		"quizAttempts": st.QuizAttempts, "avgScore": st.AvgScore, "quizBySubject": quiz,
		"wrongbook": st.Wrongbook, "favorites": st.Favorites, "comments": st.Comments, "notes": st.Notes, "mastered": st.Mastered,
	}
}

// ---- 站内信 ----

func (s *Store) addMessageLocked(m *Message) {
	if m.ID == "" {
		m.ID = newID("m_")
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now()
	}
	if m.Type == "" {
		m.Type = "system"
	}
	s.d.Messages = append(s.d.Messages, m)
}

func (s *Store) hasMessageKeyLocked(key string) bool {
	if key == "" {
		return false
	}
	for i := len(s.d.Messages) - 1; i >= 0; i-- {
		if s.d.Messages[i].Key == key {
			return true
		}
	}
	return false
}

// SendMessage 管理员发送站内信：userIDs 为空表示全体广播。
func (s *Store) SendMessage(userIDs []string, title, content string, from *PublicUser, typ, link string) (*Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fromID, fromName := "", ""
	if from != nil {
		fromID, fromName = from.ID, from.Nickname
	}
	m := &Message{Title: clip(strings.TrimSpace(title), 60), Content: clip(strings.TrimSpace(content), 2000), Type: typ, Link: link, From: fromID, FromName: fromName, ReadBy: map[string]time.Time{}}
	if len(userIDs) == 1 {
		m.UserID = userIDs[0]
	} else if len(userIDs) > 1 {
		// 多个指定用户：各自发一条，内容相同
		for _, uid := range userIDs {
			cp := *m
			cp.ID = ""
			cp.UserID = uid
			s.addMessageLocked(&cp)
			s.putMessage(s.d.Messages[len(s.d.Messages)-1])
		}
		return m, nil
	}
	s.addMessageLocked(m)
	s.putMessage(m)
	return m, nil
}

// visibleMessagesLocked 返回用户可见的站内信（自己的 + 注册之后的全体广播），时间倒序。
func (s *Store) visibleMessagesLocked(user *PublicUser) []*Message {
	out := []*Message{}
	for i := len(s.d.Messages) - 1; i >= 0; i-- {
		m := s.d.Messages[i]
		if m.UserID == user.ID || (m.UserID == "" && m.CreatedAt.After(user.CreatedAt)) {
			out = append(out, m)
		}
	}
	return out
}

type MessageView struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Type      string    `json:"type"`
	Link      string    `json:"link,omitempty"`
	From      string    `json:"from,omitempty"`
	FromName  string    `json:"fromName,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	Read      bool      `json:"read"`
	Broadcast bool      `json:"broadcast"`
}

func messageView(m *Message, userID string) MessageView {
	return MessageView{
		ID: m.ID, Title: m.Title, Content: m.Content, Type: m.Type, Link: m.Link, From: m.From, FromName: m.FromName,
		CreatedAt: m.CreatedAt, Read: !m.ReadBy[userID].IsZero(), Broadcast: m.UserID == "",
	}
}

func (s *Store) ListMessages(user *PublicUser, page, size int) ([]MessageView, int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := s.visibleMessagesLocked(user)
	unread := 0
	for _, m := range all {
		if m.ReadBy[user.ID].IsZero() {
			unread++
		}
	}
	total := len(all)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	out := []MessageView{}
	for _, m := range all[start:end] {
		out = append(out, messageView(m, user.ID))
	}
	return out, total, unread
}

func (s *Store) UnreadCount(userID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.d.Users[userID]
	if !ok {
		return 0
	}
	n := 0
	for _, m := range s.d.Messages {
		if (m.UserID == userID || (m.UserID == "" && m.CreatedAt.After(u.CreatedAt))) && m.ReadBy[userID].IsZero() {
			n++
		}
	}
	return n
}

// MarkRead 标记站内信已读；ids 为空表示全部。
func (s *Store) MarkRead(userID string, ids []string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	set := map[string]bool{}
	for _, id := range ids {
		set[id] = true
	}
	now := time.Now()
	n := 0
	for _, m := range s.d.Messages {
		if len(ids) > 0 && !set[m.ID] {
			continue
		}
		if m.UserID == userID || m.UserID == "" {
			if m.ReadBy == nil {
				m.ReadBy = map[string]time.Time{}
			}
			if m.ReadBy[userID].IsZero() {
				m.ReadBy[userID] = now
				s.putMessage(m)
				n++
			}
		}
	}
	return n
}

// AllMessages 后台查看已发送的站内信。
func (s *Store) AllMessages(page, size int) ([]map[string]any, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]*Message, 0, len(s.d.Messages))
	for i := len(s.d.Messages) - 1; i >= 0; i-- {
		all = append(all, s.d.Messages[i])
	}
	total := len(all)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	out := []map[string]any{}
	for _, m := range all[start:end] {
		read := 0
		if m.UserID == "" {
			// 广播：按已注册用户数估算触达
			for uid := range s.d.Users {
				if !m.ReadBy[uid].IsZero() {
					read++
				}
			}
		} else if !m.ReadBy[m.UserID].IsZero() {
			read = 1
		}
		out = append(out, map[string]any{
			"id": m.ID, "userId": m.UserID, "title": m.Title, "content": m.Content, "type": m.Type,
			"from": m.From, "createdAt": m.CreatedAt, "read": read,
		})
	}
	return out, total
}

func (s *Store) DeleteMessage(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, m := range s.d.Messages {
		if m.ID == id {
			s.d.Messages = append(s.d.Messages[:i], s.d.Messages[i+1:]...)
			s.delRow("messages", id, "")
			return true
		}
	}
	return false
}

// ---- 反馈 / 举报 ----

func (s *Store) AddFeedback(userID, nickname, content, contact, page, device string) *Feedback {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := &Feedback{
		ID: newID("f_"), UserID: userID, Nickname: nickname, Content: content, Contact: contact, Page: page, Device: device,
		Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	s.d.Feedback = append(s.d.Feedback, f)
	s.putFeedback(f)
	cp := *f
	return &cp
}

func (s *Store) ListFeedback(status string) []Feedback {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Feedback{}
	for i := len(s.d.Feedback) - 1; i >= 0; i-- {
		f := s.d.Feedback[i]
		if status == "" || status == "all" || f.Status == status {
			out = append(out, *f)
		}
	}
	return out
}

func (s *Store) UpdateFeedback(id, status, reply, note string) (*Feedback, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.d.Feedback {
		if f.ID != id {
			continue
		}
		if status != "" {
			f.Status = status
		}
		f.Reply = clip(strings.TrimSpace(reply), 1000)
		f.Note = clip(strings.TrimSpace(note), 500)
		f.UpdatedAt = time.Now()
		cp := *f
		s.putFeedback(f)
		return &cp, nil
	}
	return nil, ErrNotFound
}

func (s *Store) DeleteFeedback(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, f := range s.d.Feedback {
		if f.ID == id {
			s.d.Feedback = append(s.d.Feedback[:i], s.d.Feedback[i+1:]...)
			s.delRow("feedback", id, "")
			return true
		}
	}
	return false
}

func (s *Store) AddReport(typ, targetID string, user *PublicUser, reason, detail string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := &Report{ID: newID("r_"), Type: typ, TargetID: targetID, UserID: user.ID, Reason: reason, Detail: detail, Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	s.d.Reports = append(s.d.Reports, r)
	s.putReport(r)
}

func (s *Store) ListReports(status string) []Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Report{}
	for i := len(s.d.Reports) - 1; i >= 0; i-- {
		r := s.d.Reports[i]
		if status == "" || status == "all" || r.Status == status {
			out = append(out, *r)
		}
	}
	return out
}

func (s *Store) Report(id string) (*Report, *Comment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.d.Reports {
		if r.ID == id {
			cp := *r
			return &cp, s.findCommentLocked(r.TargetID)
		}
	}
	return nil, nil
}

func (s *Store) SetReportStatus(id, status string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.d.Reports {
		if r.ID == id {
			r.Status = status
			r.UpdatedAt = time.Now()
			s.putReport(r)
			return true
		}
	}
	return false
}

// ---- 概览 / 日志 ----

// Dashboard 生成后台概览：总量、今日、每日趋势、最近动态与分布。
func (s *Store) Dashboard(days int) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if days != 30 {
		days = 7
	}
	now := time.Now()
	totals := map[string]int{}
	vip, banned := 0, 0
	for _, u := range s.d.Users {
		if u.Role == RoleAdmin {
			totals["admins"]++
		}
		if u.VIP && now.Before(u.VIPExpire) {
			vip++
		}
		if s.isBannedLocked(u) {
			banned++
		}
	}
	totals["users"] = len(s.d.Users)
	totals["vipActive"] = vip
	totals["banned"] = banned
	for _, list := range s.d.Favorites {
		totals["favorites"] += len(list)
	}
	for _, c := range s.d.Comments {
		if c.Status != "deleted" {
			totals["comments"]++
		}
	}
	totals["quizAttempts"] = len(s.d.QuizAttempts)
	for _, p := range s.d.Pomo {
		totals["focusMinutes"] += p.Minutes
		totals["pomoCount"]++
	}
	totals["wrongbook"] = 0
	for _, m := range s.d.WrongBook {
		for _, e := range m {
			if !e.Mastered {
				totals["wrongbook"]++
			}
		}
	}
	for _, f := range s.d.Feedback {
		if f.Status == "pending" {
			totals["feedbackPending"]++
		}
	}
	for _, r := range s.d.Reports {
		if r.Status == "pending" {
			totals["reportsPending"]++
		}
	}
	totals["sessions"] = len(s.d.Sessions)

	trend := make([]map[string]any, 0, days)
	for i := days - 1; i >= 0; i-- {
		day := dayKey(now.AddDate(0, 0, -i))
		st := s.d.Daily[day]
		row := map[string]any{"date": day, "newUsers": 0, "active": 0, "views": 0, "comments": 0, "quiz": 0, "focus": 0, "logins": 0}
		for _, u := range s.d.Users {
			if dayKey(u.CreatedAt) == day {
				row["newUsers"] = row["newUsers"].(int) + 1
			}
		}
		for _, m := range s.d.Activity {
			if m[day] > 0 {
				row["active"] = row["active"].(int) + 1
			}
		}
		if st != nil {
			row["views"] = st.Views
			row["comments"] = st.Comments
			row["quiz"] = st.QuizAttempts
			row["focus"] = st.PomoMinutes
			row["logins"] = st.Logins
		}
		trend = append(trend, row)
	}
	last := trend[len(trend)-1]
	todayStat := map[string]int{
		"newUsers": last["newUsers"].(int), "active": last["active"].(int), "views": last["views"].(int),
		"comments": last["comments"].(int), "quiz": last["quiz"].(int), "focus": last["focus"].(int), "logins": last["logins"].(int),
	}
	// 分布
	gradeDist := map[string]int{}
	subjDist := map[string]int{}
	for _, u := range s.d.Users {
		g := u.Grade
		if g == "" {
			g = "未设置"
		}
		gradeDist[g]++
		for _, sid := range u.Learning {
			subjDist[sid]++
		}
	}
	// 热门知识点
	pop := map[string]*TopicPop{}
	for id, v := range s.d.TopicViews {
		x := pop[id]
		if x == nil {
			x = &TopicPop{}
			pop[id] = x
		}
		x.Views = v
	}
	for _, list := range s.d.Favorites {
		for _, f := range list {
			x := pop[f.TopicID]
			if x == nil {
				x = &TopicPop{}
				pop[f.TopicID] = x
			}
			x.Favorites++
		}
	}
	for _, c := range s.d.Comments {
		if c.Status == "deleted" {
			continue
		}
		x := pop[c.TopicID]
		if x == nil {
			x = &TopicPop{}
			pop[c.TopicID] = x
		}
		x.Comments++
	}
	return map[string]any{
		"totals": totals, "today": todayStat, "trend": trend,
		"gradeDist": gradeDist, "subjectDist": subjDist,
		"popularity": pop,
	}
}

// TopicPop 是知识点的热度指标。
type TopicPop struct {
	Views     int
	Favorites int
	Comments  int
}

// Popularity 返回全部知识点的热度数据（播放 / 收藏 / 评论）。
func (s *Store) Popularity() map[string]*TopicPop {
	data := s.Dashboard(7)
	pop, _ := data["popularity"].(map[string]*TopicPop)
	return pop
}

func (s *Store) RecentComments(n int) []*Comment {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []*Comment{}
	for i := len(s.d.Comments) - 1; i >= 0 && len(out) < n; i-- {
		c := s.d.Comments[i]
		if c.Status == "deleted" {
			continue
		}
		out = append(out, commentView(c, ""))
	}
	return out
}

func (s *Store) AuditPage(page, size int, adminID, action string) ([]AuditEntry, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]AuditEntry, 0, len(s.d.AuditLog))
	for i := len(s.d.AuditLog) - 1; i >= 0; i-- {
		a := s.d.AuditLog[i]
		if (adminID == "" || a.AdminID == adminID) && (action == "" || a.Action == action) {
			all = append(all, *a)
		}
	}
	return paginate(all, page, size)
}

func (s *Store) LoginLogPage(page, size int, success string) ([]LoginEntry, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]LoginEntry, 0, len(s.d.LoginLog))
	for i := len(s.d.LoginLog) - 1; i >= 0; i-- {
		l := s.d.LoginLog[i]
		if success == "ok" && !l.Success || success == "fail" && l.Success {
			continue
		}
		all = append(all, *l)
	}
	return paginate(all, page, size)
}

func paginate[T any](all []T, page, size int) ([]T, int) {
	total := len(all)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	return all[start:end], total
}

// ResetStats 清空播放量 / 广告统计 / 每日统计（保留用户数据）。
func (s *Store) ResetStats() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.TopicViews = map[string]int{}
	s.d.Daily = map[string]*DayStat{}
	s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'topicViews'`)
	s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'daily'`)
	for _, st := range s.d.AdStats {
		st.Impressions = 0
		st.Clicks = 0
		s.putAdStat(st)
	}
}

// ExportData 导出某个用户的全部个人数据（GDPR 式导出）。
func (s *Store) ExportData(userID string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.d.Users[userID]
	if u == nil {
		return nil
	}
	comments := []*Comment{}
	for _, c := range s.d.Comments {
		if c.UserID == userID {
			comments = append(comments, commentView(c, userID))
		}
	}
	pomo := []PomoSession{}
	for _, p := range s.d.Pomo {
		if p.UserID == userID {
			pomo = append(pomo, *p)
		}
	}
	attempts := []QuizAttempt{}
	for _, a := range s.d.QuizAttempts {
		if a.UserID == userID {
			attempts = append(attempts, a)
		}
	}
	downloads := []Download{}
	for _, d := range s.d.Downloads {
		if d.UserID == userID {
			downloads = append(downloads, d)
		}
	}
	return map[string]any{
		"profile": publicUser(u), "settings": u.Settings,
		"favorites": s.d.Favorites[userID], "history": s.d.History[userID],
		"notes": s.d.Notes[userID], "mastery": s.d.Mastery[userID], "wrongBook": s.d.WrongBook[userID],
		"quizAttempts": attempts, "comments": comments, "pomodoro": pomo, "downloads": downloads,
	}
}
