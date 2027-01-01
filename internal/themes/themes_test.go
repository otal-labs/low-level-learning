package themes

import (
	"testing"

	"github.com/otal-labs/low-level-learning/internal/store/storetest"
)

func TestOwnThemes(t *testing.T) {
	s := New(storetest.New(t))
	good := Palette{Name: " Mine ", Ground: "#f3f0ea", Text: "#34302a", Accent: "#1d6168", C: "#2b67aa", Cpp: "#a5570f", Code: map[string]string{"keyword": "#8f2c86"}}
	saved, err := s.Save(good)
	if err != nil || saved.ID == "" || saved.Name != "Mine" {
		t.Fatalf("saved %+v, %v", saved, err)
	}
	bad := saved
	bad.Code = map[string]string{"keyword": "red; background: url(x)"}
	if _, err := s.Save(bad); err == nil {
		t.Error("something that is no colour was saved")
	}
	bad = saved
	bad.Corners = "1;background:red"
	if _, err := s.Save(bad); err == nil {
		t.Error("corners that are none were saved")
	}
	saved.Corners = Square
	saved.Text = "#000000"
	if _, err := s.Save(saved); err != nil {
		t.Error(err)
	}
	if list, err := s.List(); err != nil || len(list) != 1 || list[0].Corners != Square || list[0].Text != "#000000" || list[0].Code["keyword"] != "#8f2c86" {
		t.Errorf("the list is %+v, %v", list, err)
	}
	if err := s.Delete(saved.ID); err != nil {
		t.Error(err)
	}
	if _, err := s.Save(saved); err == nil {
		t.Error("a deleted theme came back")
	}
}
