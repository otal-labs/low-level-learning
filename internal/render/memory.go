package render

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// MemoryCard is a drawing of memory: boxes, some of which point at others. It is written by hand, so every field may be left out.
// Areas are one picture, and Steps are several next to each other, such as before and after. A card that is ready to show has Steps
// only. The titles, names and notes are HTML then.
type MemoryCard struct {
	Title string       `json:"title"`
	Areas []MemoryArea `json:"areas"`
	Steps []MemoryStep `json:"steps"`
	// Text stands below the drawing.
	Text string `json:"text"`
	// Words say what the drawing shows, for who cannot see it. They are made from the rest.
	Words string `json:"words"`
}

// MemoryStep is one picture of several.
type MemoryStep struct {
	Title string       `json:"title"`
	Areas []MemoryArea `json:"areas"`
}

// MemoryArea is a part of memory, such as the stack, one frame, or a block on the heap.
type MemoryArea struct {
	Name  string       `json:"name"`
	Cells []MemoryCell `json:"cells"`
	// Row puts the cells side by side. Array is short for a row of nothing but values, where an empty one is a free cell.
	Row   bool     `json:"row"`
	Array []string `json:"array"`
	// Below puts the area under the one before it, and not beside it.
	Below bool `json:"below"`
	// Bad marks every cell, such as a whole block after free.
	Bad  bool   `json:"bad"`
	Note string `json:"note"`
}

// MemoryCell is one box.
type MemoryCell struct {
	// Label is the name of a variable. In a row it is the index, which is counted when it is left out.
	Label string `json:"label"`
	Value string `json:"value"`
	// Value may be left out for a pointer: it gets the address of what it points at, and that stands there too.
	//
	// To is what a pointer points at: the label of a cell, the name of an area for its first cell, or name[label]. On a card that is
	// ready it is the place of that cell, such as "1.0" for the first one in the second area.
	To string `json:"to"`
	// Bad marks memory that must not be used, such as after free. Free is room with nothing in it that counts, such as padding.
	Bad  bool `json:"bad"`
	Free bool `json:"free"`
	// Outside is a place that belongs to somebody else, such as the one behind the end of an array. It is never read or written.
	Outside bool `json:"outside"`
	// Bytes is the size. With it the box is drawn to scale.
	Bytes   int    `json:"bytes"`
	Address string `json:"address"`
}

func strict(data []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()

	return d.Decode(into)
}

// CheckMemory says what is wrong with a drawing: JSON that does not parse, a field that does not exist, or an arrow to nowhere.
func CheckMemory(code string) error {
	_, err := readMemory(code)

	return err
}

// readMemory gives a card as soon as there is something to show, also with an error.
func readMemory(code string) (*MemoryCard, error) {
	card := &MemoryCard{}
	err := strict([]byte(code), card)

	return card.ready(err)
}

// ready makes a card that was written by hand ready to show, and adds what is wrong with it to err.
func (card *MemoryCard) ready(err error) (*MemoryCard, error) {
	if len(card.Areas) > 0 {
		card.Steps = append([]MemoryStep{{Areas: card.Areas}}, card.Steps...)
		card.Areas = nil
	}
	if len(card.Steps) == 0 {
		return nil, errors.Join(err, errors.New("there is nothing to draw"))
	}
	words := []string{card.Title}
	places := addresses{}
	for i := range card.Steps {
		said, wrong := card.Steps[i].ready(places)
		err = errors.Join(err, wrong)
		words = append(words, said...)
	}
	card.Words = sentences(append(words, card.Text))
	card.Title, card.Text = Inline(card.Title), Inline(card.Text)

	return card, err
}

func (s *MemoryStep) ready(known addresses) ([]string, error) {
	var err error
	words := []string{s.Title}
	for i := range s.Areas {
		for _, value := range s.Areas[i].Array {
			s.Areas[i].Row = true
			s.Areas[i].Cells = append(s.Areas[i].Cells, MemoryCell{Value: value, Free: value == ""})
		}
		s.Areas[i].Array = nil
		for j := range s.Areas[i].Cells {
			s.Areas[i].Cells[j].Bad = s.Areas[i].Cells[j].Bad || s.Areas[i].Bad
		}
	}
	places := s.places()
	for i := range s.Areas {
		area := &s.Areas[i]
		if len(area.Cells) == 0 {
			err = errors.Join(err, fmt.Errorf("the area %q has no cells", area.Name))
		}
		said := make([]string, len(area.Cells))
		for j := range area.Cells {
			cell := &area.Cells[j]
			said[j] = cell.words(area.Row)
			if cell.To == "" {
				continue
			}
			place, ok := places[bare(cell.To)]
			if !ok {
				err = errors.Join(err, fmt.Errorf("nothing is called %q, which %q points at", cell.To, cell.Label))
			}
			cell.To = place
		}
		name := area.Name
		if area.Row {
			name = strings.TrimSpace(name + " (side by side)")
		}
		if name != "" {
			name += ": "
		}
		words = append(words, name+strings.Join(said, ", "), area.Note)
	}
	s.point(known)
	for i := range s.Areas {
		s.Areas[i].Name, s.Areas[i].Note = Inline(s.Areas[i].Name), Inline(s.Areas[i].Note)
	}
	s.Title = Inline(s.Title)

	return words, err
}

// addresses are where the areas of a card begin, by their names: what has the same name before and after is in the same place.
type addresses map[string]int

func (a addresses) of(name string, index int) int {
	if name == "" {
		name = strconv.Itoa(index)
	}
	if _, ok := a[name]; !ok {
		// The stack lies far above everything else. The numbers are short, to be read and compared.
		a[name] = 0x5a10 + 0x40*len(a)
		if strings.Contains(name, "stack") || strings.Contains(name, "frame") || strings.Contains(name, "call") {
			a[name] = 0x7f10 + 0x40*len(a)
		}
	}

	return a[name]
}

// point gives a pointer without a value the address of what it points at, and writes the address there too.
func (s *MemoryStep) point(known addresses) {
	for i := range s.Areas {
		for j := range s.Areas[i].Cells {
			cell := &s.Areas[i].Cells[j]
			var at, in int
			if n, _ := fmt.Sscanf(cell.To, "%d.%d", &at, &in); n != 2 {
				continue
			}
			target := &s.Areas[at].Cells[in]
			if target.Address == "" && strings.HasPrefix(cell.Value, "0x") {
				target.Address = cell.Value
			}
			if cell.Value != "" {
				continue
			}
			if target.Address == "" {
				address := known.of(bare(s.Areas[at].Name), at)
				for k, c := range s.Areas[at].Cells[:in+1] {
					if k > 0 {
						address += s.Areas[at].Cells[k-1].size()
					}
					address = (address + c.size() - 1) / c.size() * c.size()
				}
				target.Address = fmt.Sprintf("0x%x", address)
			}
			cell.Value = target.Address
		}
	}
}

// size is how many bytes a cell most likely has: a pointer has 8, a character 1, and a number 4.
func (c MemoryCell) size() int {
	switch {
	case c.Bytes > 0:
		return c.Bytes
	case c.To != "" || c.Value == "nullptr" || c.Value == "NULL":
		return 8
	case strings.HasPrefix(c.Value, "'"):
		return 1
	}

	return 4
}

// places finds everything an arrow can point at. A label counts before the name of an area, and that before a value.
func (s *MemoryStep) places() map[string]string {
	places := map[string]string{}
	add := func(name, place string) {
		if _, taken := places[name]; !taken && name != "" {
			places[name] = place
		}
	}
	each := func(do func(area MemoryArea, cell MemoryCell, i, j int, place string)) {
		for i, area := range s.Areas {
			for j, cell := range area.Cells {
				do(area, cell, i, j, fmt.Sprintf("%d.%d", i, j))
			}
		}
	}
	each(func(_ MemoryArea, cell MemoryCell, _, _ int, place string) { add(bare(cell.Label), place) })
	each(func(area MemoryArea, cell MemoryCell, _, j int, place string) {
		if j == 0 {
			add(bare(area.Name), place)
		}
		label := cell.Label
		if label == "" {
			label = strconv.Itoa(j)
		}
		add(bare(area.Name)+"["+bare(label)+"]", place)
	})
	each(func(_ MemoryArea, cell MemoryCell, _, _ int, place string) { add(cell.Value, place) })

	return places
}

func (c MemoryCell) words(row bool) string {
	var b strings.Builder
	b.WriteString(c.Label)
	if c.Address != "" {
		b.WriteString(" at address " + c.Address)
	}
	if c.Bytes > 0 {
		b.WriteString(" of " + strconv.Itoa(c.Bytes) + " byte")
		if c.Bytes > 1 {
			b.WriteString("s")
		}
	}
	if c.Value != "" {
		if b.Len() > 0 && !row {
			b.WriteString(" holds")
		}
		b.WriteString(" " + c.Value)
	}
	if c.To != "" {
		b.WriteString(" points at " + c.To)
	}
	if c.Free && c.Value == "" {
		b.WriteString(" free")
	}
	if c.Outside {
		b.WriteString(" not yours")
	}
	if c.Bad {
		b.WriteString(" must not be used")
	}

	return strings.TrimSpace(b.String())
}

func bare(name string) string {
	return strings.ReplaceAll(name, "`", "")
}

func sentences(parts []string) string {
	var b strings.Builder
	for _, part := range parts {
		part = strings.TrimSpace(bare(part))
		if part == "" {
			continue
		}
		b.WriteString(part)
		if !strings.ContainsAny(part[len(part)-1:], ".?!:") {
			b.WriteString(".")
		}
		b.WriteString(" ")
	}

	return strings.TrimSpace(b.String())
}
