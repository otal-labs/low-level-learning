package tutor

import "strings"

// marks takes the marks out of what goes into the chat. The local model closes the chat's part, which nobody told it to.
var marks = strings.NewReplacer(chatMark, "", "</chat>", "")

// Split takes an answer of a call apart: what is spoken, and what goes into the chat. While the answer still arrives,
// complete is false and an end that could become a mark is held back, so what is spoken only ever grows. Both are empty for an
// answer that says nothing.
func Split(answer string, complete bool) (spoken, inChat string) {
	answer = strings.TrimLeft(answer, " \n")
	if strings.HasPrefix(answer, quietMark) {
		return "", ""
	}
	// Code begins the chat's part even when the model forgot to say so: it must never be read out.
	at, skip := len(answer), 0
	for _, mark := range []string{chatMark, "```"} {
		if i := strings.Index(answer, mark); i >= 0 && i < at {
			at, skip = i, 0
			if mark == chatMark {
				skip = len(mark)
			}
		}
	}
	spoken = answer[:at]
	if at < len(answer) {
		return spoken, strings.TrimSpace(marks.Replace(answer[at+skip:]))
	}
	if !complete {
		for _, mark := range []string{chatMark, quietMark, "```"} {
			for n := min(len(mark)-1, len(spoken)); n > 0; n-- {
				if strings.HasSuffix(spoken, mark[:n]) {
					return spoken[:len(spoken)-n], ""
				}
			}
		}
	}

	return spoken, ""
}
