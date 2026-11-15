package main

import (
	"reflect"

	"github.com/wicanr2/kol-remake-cht/internal/battle"
)

// 兩種文字在同一動作完成後由唯讀快照產生。切換不重跑 Step、擲骰或發獎。
type battleLocaleText struct {
	state *battle.State
	pages map[string][][]string
}

func (g *game) presentBattleText(render func(*game, *battle.State)) {
	s := g.quest.state
	cache := &battleLocaleText{state: s, pages: map[string][][]string{}}
	for _, language := range []string{"en", "zh-Hant"} {
		view, q, state := *g, *g.quest, *s
		state.Exec = s.Exec
		state.Exec.Text, state.Exec.Pending = nil, nil
		q.state, q.english = &state, language == "en"
		if g.localeTranslations != nil {
			q.trans = g.localeTranslations
		}
		if q.english {
			q.trans = nil
		}
		view.quest = &q
		if g.strings != nil {
			table := *g.strings
			table.Language = language
			view.strings = &table
		}
		render(&view, &state)
		cache.pages[language] = append([][]string{state.Exec.Text}, state.Exec.Pending...)
	}
	g.battleLocale = cache
	language := "zh-Hant"
	if g.quest.english {
		language = "en"
	}
	pages := cache.pages[language]
	s.Exec.Text, s.Exec.Pending = pages[0], pages[1:]
}

func (g *game) refreshBattleLocale(previous, language string) {
	c := g.battleLocale
	if c == nil || g.quest == nil || g.quest.state != c.state {
		return
	}
	s := c.state
	old := c.pages[previous]
	index := len(old) - len(s.Exec.Pending) - 1
	if index < 0 || index >= len(old) || !reflect.DeepEqual(old[index], s.Exec.Text) ||
		!reflect.DeepEqual(old[index+1:], s.Exec.Pending) {
		return
	}
	pages := c.pages[language]
	if index < len(pages) {
		s.Exec.Text, s.Exec.Pending = pages[index], pages[index+1:]
	}
}
