-- When it was last saved. What was there before this change says 0.
ALTER TABLE work ADD COLUMN saved INTEGER NOT NULL DEFAULT 0;

-- What the learner's code was, oldest first. files is the same JSON as in work, compressed.
CREATE TABLE code_versions (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	lesson   TEXT NOT NULL,
	language TEXT NOT NULL,
	at       INTEGER NOT NULL,
	how      TEXT NOT NULL,
	passed   INTEGER NOT NULL DEFAULT 0,
	files    BLOB NOT NULL
);
CREATE INDEX code_versions_by_lesson ON code_versions (lesson, language, id);

-- What a memory was. at is 0 for one that was there before its first change.
CREATE TABLE memory_versions (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	memory   TEXT NOT NULL,
	at       INTEGER NOT NULL,
	how      TEXT NOT NULL,
	title    TEXT NOT NULL,
	body     TEXT NOT NULL,
	category TEXT NOT NULL,
	enabled  INTEGER NOT NULL
);
CREATE INDEX memory_versions_by_memory ON memory_versions (memory, id);
