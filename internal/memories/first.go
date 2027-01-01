package memories

// first is what a new installation starts with. Somebody who never programmed reads it. How to teach is in tutor.Instructions.
func first() []Memory {
	list := []Memory{
		{ID: "languages", Title: "C and C++ only", Category: Tutor, Body: "Teach me C and C++, and no other language."},
		{ID: "ceiling", Title: "Not too far", Category: Tutor, Body: "Take me to a good middle level. When something is for experts, tell me so and name a book I can read later."},
		{ID: "practical", Title: "Show me the real work too", Category: Tutor, Body: "Whenever it fits, also show me how programs are built, tested and repaired outside of a lesson."},
		{ID: "guide", Title: "Hints, not solutions", Category: Tutor, Body: "Give me hints and questions, and never the finished solution."},
	}
	for i := range list {
		list[i].Enabled = true
	}

	return list
}
