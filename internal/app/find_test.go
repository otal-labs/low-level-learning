package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/store/storetest"
)

func TestSearch(t *testing.T) {
	chats := chat.New(storetest.New(t))
	talk, err := chats.Create("", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := chats.Rename(talk.ID, "Zeppelins and <b>"); err != nil {
		t.Fatal(err)
	}
	f := &Find{chats: chats, course: lessons}
	for _, test := range []struct {
		query, lesson, section string
	}{
		{"pointers", "pointers-and-arrays", ""},
		{"recursion", "recursion", ""},
		{"malloc", "the-heap", "Asking and giving back"},
		{"move constructor", "moving", "What a move does"},
		{"two's complement", "integers", "How a negative number is stored"},
		{"walking past the end", "pointers-and-arrays", "Walking past the end"},
	} {
		hits, err := f.Search(test.query, curriculum.C)
		if err != nil || len(hits) == 0 {
			t.Errorf("%s: found nothing, %v", test.query, err)

			continue
		}
		if !(hits[0].LessonID == test.lesson && hits[0].Section == test.section) {
			t.Errorf("%s: the first is %s, %q", test.query, hits[0].LessonID, hits[0].Section)
		}
	}
	hits, _ := f.Search("zeppelin", curriculum.C)
	if len(hits) != 1 || hits[0].ThreadID != talk.ID {
		t.Errorf("the conversation is not found: %+v", hits)
	}
	if _, err := chats.Add(talk.ID, chat.Message{Role: chat.Learner, Text: "How do balloons steer?"}); err != nil {
		t.Fatal(err)
	}
	if hits, _ = f.Search("balloons", curriculum.C); len(hits) != 1 {
		t.Errorf("what was said since the last search is not found: %+v", hits)
	}
	if hits, _ := f.Search("nowhere to be found", curriculum.C); len(hits) != 0 {
		t.Errorf("found %+v", hits)
	}
	// What is shown comes from texts with < and & in them.
	hits, _ = f.Search("std::vector<int>", curriculum.Cpp)
	if len(hits) == 0 || strings.Contains(hits[0].Text, "<int>") || !strings.Contains(hits[0].Text, "<mark>std::vector&lt;int&gt;</mark>") {
		t.Errorf("the piece is not safe or not marked: %+v", hits[:min(1, len(hits))])
	}
	// The section that C++ says more about is still shown in C to who learns C.
	hits, _ = f.Search("loop", curriculum.C)
	if !slices.ContainsFunc(hits, func(h Hit) bool { return h.Section == "Skipping and leaving" && h.Language == curriculum.C }) {
		t.Errorf("not in the learner's language: %+v", hits)
	}

	if _, err := chats.Add(talk.ID, chat.Message{Role: chat.Learner, Text: "Über `*p` und `a || b`: if (a < 39 && b > 'x')"}); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]string{
		"über":       "<mark>Über</mark> *p und a || b",
		"*p zeppel":  "Über <mark>*p</mark> und",
		"amp zeppel": "",
		"39 über":    "&lt; <mark>39</mark> &amp;&amp; b &gt; &#39;x&#39;",
	} {
		hits, _ := f.Search(query, curriculum.C)
		i := slices.IndexFunc(hits, func(h Hit) bool { return h.ThreadID == talk.ID })
		if (i >= 0) != (want != "") || i >= 0 && !strings.Contains(hits[i].Text, want) {
			t.Errorf("%s: %+v", query, hits)
		}
	}
	if err := chats.Delete(talk.ID); err != nil {
		t.Fatal(err)
	}
	if hits, _ := f.Search("zeppelin", curriculum.C); len(hits) != 0 {
		t.Errorf("a conversation that was deleted is found: %+v", hits)
	}
}
