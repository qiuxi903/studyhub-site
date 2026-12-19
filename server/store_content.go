package main

// 本文件：管理后台对内容的修改全部写入 ContentOverlay（覆盖层），
// 生效内容 = 内置内容 ⊕ 覆盖层，重建由 Server.rebuildContent() 完成。

func (s *Store) updateOverlay(fn func(o *ContentOverlay)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.Overlay.init()
	fn(s.d.Overlay)
	s.putRow("meta", "overlay", "", "", s.d.Overlay)
	return nil
}

// putEntity 保存一个实体的覆盖记录（新建或编辑）。
func (s *Store) putTopic(t *Topic) error {
	return s.updateOverlay(func(o *ContentOverlay) { o.Topics[t.ID] = t })
}
func (s *Store) putQuiz(q *Quiz) error {
	return s.updateOverlay(func(o *ContentOverlay) { o.Quizzes[q.ID] = q })
}
func (s *Store) putFormula(f *Formula) error {
	return s.updateOverlay(func(o *ContentOverlay) { o.Formulas[f.ID] = f })
}
func (s *Store) putDoc(d *LibraryDoc, body string) error {
	return s.updateOverlay(func(o *ContentOverlay) {
		o.Library[d.ID] = d
		o.LibraryBodies[d.ID] = body
	})
}
func (s *Store) putAd(a *Ad) error {
	return s.updateOverlay(func(o *ContentOverlay) { o.Ads[a.ID] = a })
}
func (s *Store) putSubject(sub *Subject) error {
	return s.updateOverlay(func(o *ContentOverlay) { o.Subjects[sub.ID] = sub })
}

// restoreEntity 撤销对内置实体的修改，恢复成 content.json 的原始内容。
func (s *Store) restoreEntity(kind, id string) error {
	return s.updateOverlay(func(o *ContentOverlay) {
		switch kind {
		case "topic":
			delete(o.Topics, id)
		case "quiz":
			delete(o.Quizzes, id)
		case "formula":
			delete(o.Formulas, id)
		case "doc":
			delete(o.Library, id)
			delete(o.LibraryBodies, id)
		case "ad":
			delete(o.Ads, id)
		case "subject":
			delete(o.Subjects, id)
		}
		delete(o.Deleted, kind+":"+id)
	})
}

// deleteTopic 删除知识点及其随堂练习，并清理与之关联的用户数据。
// inBase 表示它来自内置内容（需要打删除标记），否则是后台新建的（直接移除覆盖记录）。
func (s *Store) deleteTopic(id string, quizIDs map[string]bool, quizInBase func(string) bool, inBase bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ov := s.d.Overlay
	ov.init()
	if inBase {
		ov.Deleted["topic:"+id] = true
	} else {
		delete(ov.Topics, id)
	}
	for qid := range quizIDs {
		if quizInBase(qid) {
			ov.Deleted["quiz:"+qid] = true
		} else {
			delete(ov.Quizzes, qid)
		}
	}
	// 用户数据：评论 / 收藏 / 进度 / 笔记 / 要点掌握 / 错题
	keepC := s.d.Comments[:0]
	removedComments := []docKey{}
	for _, c := range s.d.Comments {
		if c.TopicID != id {
			keepC = append(keepC, c)
		} else {
			removedComments = append(removedComments, docKey{coll: "comments", id: c.ID})
		}
	}
	s.d.Comments = keepC
	s.delRows(removedComments)
	for uid, list := range s.d.Favorites {
		out := list[:0]
		for _, f := range list {
			if f.TopicID != id {
				out = append(out, f)
			}
		}
		s.d.Favorites[uid] = out
	}
	for uid := range s.d.History {
		delete(s.d.History[uid], id)
	}
	for uid := range s.d.Notes {
		delete(s.d.Notes[uid], id)
	}
	for uid := range s.d.Mastery {
		delete(s.d.Mastery[uid], id)
	}
	for uid := range s.d.WrongBook {
		for qid := range s.d.WrongBook[uid] {
			if quizIDs[qid] {
				delete(s.d.WrongBook[uid], qid)
			}
		}
	}
	delete(s.d.TopicViews, id)
	// 同步到 SQLite
	s.deleteRowsWhere(`DELETE FROM docs WHERE sub = ? AND coll IN ('favorites', 'history', 'notes', 'mastery')`, id)
	for qid := range quizIDs {
		s.deleteRowsWhere(`DELETE FROM docs WHERE coll = 'wrong' AND sub = ?`, qid)
	}
	s.delRow("topicViews", id, "")
	s.putRow("meta", "overlay", "", "", s.d.Overlay)
	return nil
}

// deleteEntity 删除题库 / 公式 / 资料 / 广告 / 学科。
func (s *Store) deleteEntity(kind, id string, inBase bool) error {
	return s.updateOverlay(func(o *ContentOverlay) {
		switch kind {
		case "quiz":
			if inBase {
				o.Deleted["quiz:"+id] = true
			} else {
				delete(o.Quizzes, id)
			}
		case "formula":
			if inBase {
				o.Deleted["formula:"+id] = true
			} else {
				delete(o.Formulas, id)
			}
		case "doc":
			if inBase {
				o.Deleted["doc:"+id] = true
			} else {
				delete(o.Library, id)
				delete(o.LibraryBodies, id)
			}
		case "ad":
			if inBase {
				o.Deleted["ad:"+id] = true
			} else {
				delete(o.Ads, id)
			}
		case "subject":
			if inBase {
				o.Deleted["subject:"+id] = true
			} else {
				delete(o.Subjects, id)
			}
		}
	})
}

// setContentOrder 保存某类实体的展示顺序（subjects / quizzes / formulas / library / ads）。
func (s *Store) setContentOrder(key string, ids []string) error {
	return s.updateOverlay(func(o *ContentOverlay) {
		if len(ids) == 0 {
			delete(o.Order, key)
			return
		}
		if o.Order == nil {
			o.Order = map[string][]string{}
		}
		o.Order[key] = ids
	})
}

// OverlayEdited 返回哪些实体被后台修改/新建过（列表上打「已修改」标记）。
func (s *Store) OverlayEdited() (topics, quizzes, formulas, docs, ads, subjects map[string]bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := s.d.Overlay
	topics, quizzes, formulas, docs, ads, subjects = map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for k := range o.Topics {
		topics[k] = true
	}
	for k := range o.Quizzes {
		quizzes[k] = true
	}
	for k := range o.Formulas {
		formulas[k] = true
	}
	for k := range o.Library {
		docs[k] = true
	}
	for k := range o.Ads {
		ads[k] = true
	}
	for k := range o.Subjects {
		subjects[k] = true
	}
	return topics, quizzes, formulas, docs, ads, subjects
}
