package local

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/otal-labs/low-level-learning/internal/settings"
)

// mostTokens bounds what is used of the window of somebody else's server. Some have a million tokens, and reading a whole conversation of that
// takes minutes.
const mostTokens = 65536

// Served is what the model server at the address in the settings says about itself.
type Served struct {
	url string
	id  string
	// Name is its model's name, to be read by people, and empty when it says none.
	Name string
	// Efforts are the levels of thinking it has, without off. It has none when it only thinks or does not.
	Efforts []settings.Effort
	window  int
	// asleep is true while its model is not loaded, which the next question changes.
	asleep bool
}

// Served is what is known of the server at the address in the settings, and empty without one.
func (p *Provider) Served() Served {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.served.url != p.address() {
		return Served{}
	}

	return p.served
}

// address is the server in the settings, empty to start one.
func (p *Provider) address() string { return strings.TrimRight(strings.TrimSpace(p.cfg.URL()), "/") }

// ask finds out what the server at url has. What it does not say stays empty: the plain way works with every llama-server.
func (p *Provider) ask(ctx context.Context, url string) Served {
	p.mu.Lock()
	s := p.served
	p.mu.Unlock()
	var list struct {
		Data []struct {
			ID     string `json:"id"`
			Status struct {
				Value string `json:"value"`
			} `json:"status"`
		} `json:"data"`
	}
	get(ctx, url+"/v1/models", &list)
	id, asleep := "", false
	if len(list.Data) > 0 {
		id, asleep = list.Data[0].ID, !slices.Contains([]string{"", "loaded"}, list.Data[0].Status.Value)
	}
	if s.url != url || s.id != id || s.window == 0 {
		var props struct {
			Settings struct {
				Window int `json:"n_ctx"`
			} `json:"default_generation_settings"`
			Template string `json:"chat_template"`
		}
		get(ctx, url+"/props", &props)
		s = Served{url: url, id: id, Name: readable(id), Efforts: levels(props.Template), window: props.Settings.Window}
	}
	s.asleep = asleep

	return s
}

func get(ctx context.Context, url string, into any) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	_ = json.NewDecoder(resp.Body).Decode(into)
}

var (
	file     = regexp.MustCompile(`(?i)(-\d+-of-\d+)?\.gguf$`)
	weights  = regexp.MustCompile(`(?i)[-_.](UD[-_.])?(I?Q\d\w*|BF16|F16)$`)
	active   = regexp.MustCompile(`(?i)^a\d+b$`) // how many of its parameters answer at a time
	size     = regexp.MustCompile(`(?i)^\d+(\.\d+)?b$`)
	lacks    = regexp.MustCompile(`reasoning_effort not in [(\[]([^)\]]*)[)\]]`)
	capitals = regexp.MustCompile(`[A-Z]`)
)

// readable makes "Qwen4 35B Ultra" of a model's ID, which is often the name of its file.
func readable(id string) string {
	if id == "" {
		return ""
	}
	id = weights.ReplaceAllString(file.ReplaceAllString(filepath.Base(id), ""), "")
	var words []string
	for w := range strings.FieldsFuncSeq(id, func(r rune) bool { return r == '-' || r == '_' || r == ' ' }) {
		switch {
		case active.MatchString(w):
			continue
		case size.MatchString(w):
			w = strings.ToUpper(w)
		case !capitals.MatchString(w):
			w = strings.ToUpper(w[:1]) + w[1:]
		}
		words = append(words, w)
	}

	return strings.Join(words, " ")
}

// levels are the efforts that a model's template takes, which says so where it refuses the others.
func levels(template string) []settings.Effort {
	m := lacks.FindStringSubmatch(template)
	if m == nil {
		return nil
	}
	var has []settings.Effort
	for _, e := range []settings.Effort{settings.Low, settings.Medium, settings.High, settings.ExtraHigh, settings.Max} {
		if strings.Contains(m[1], fmt.Sprintf("'%s'", e)) || strings.Contains(m[1], fmt.Sprintf("%q", e)) {
			has = append(has, e)
		}
	}

	return has
}

// level is the effort to name in a request, empty where the server has no levels. Who chose none, or one that it does not have, gets High, or the
// lowest one of a server without that.
func (s Served) level(e settings.Effort) settings.Effort {
	switch {
	case len(s.Efforts) == 0 || slices.Contains(s.Efforts, e):
		if len(s.Efforts) == 0 {
			return settings.Usual
		}

		return e
	case slices.Contains(s.Efforts, settings.High):
		return settings.High
	}

	return s.Efforts[0]
}
