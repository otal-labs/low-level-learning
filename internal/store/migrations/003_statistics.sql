-- How long the learner was at a lesson, by the day where they live.
CREATE TABLE spent (
	day      TEXT NOT NULL,
	lesson   TEXT NOT NULL,
	language TEXT NOT NULL,
	seconds  INTEGER NOT NULL,
	PRIMARY KEY (day, lesson, language)
);

-- Every check of an exercise.
CREATE TABLE checks (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	lesson   TEXT NOT NULL,
	language TEXT NOT NULL,
	at       INTEGER NOT NULL,
	passed   INTEGER NOT NULL
);
