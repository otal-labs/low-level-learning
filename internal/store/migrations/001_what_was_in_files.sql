-- Times are nanoseconds since 1970, as the files had them that fine.

-- One thing each: the settings as JSON, and what has to happen only once.
CREATE TABLE kept (
	name  TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE ticks (
	lesson       TEXT NOT NULL,
	language     TEXT NOT NULL,
	done         INTEGER NOT NULL,
	completed_at INTEGER,
	PRIMARY KEY (lesson, language)
);

-- The learner's files of a lesson, as JSON: name to text.
CREATE TABLE work (
	lesson   TEXT NOT NULL,
	language TEXT NOT NULL,
	files    TEXT NOT NULL,
	PRIMARY KEY (lesson, language)
);

CREATE TABLE memories (
	position INTEGER PRIMARY KEY AUTOINCREMENT,
	id       TEXT NOT NULL UNIQUE,
	title    TEXT NOT NULL,
	body     TEXT NOT NULL,
	category TEXT NOT NULL,
	enabled  INTEGER NOT NULL
);

CREATE TABLE themes (
	position INTEGER PRIMARY KEY AUTOINCREMENT,
	id       TEXT NOT NULL UNIQUE,
	palette  TEXT NOT NULL
);

CREATE TABLE threads (
	id       TEXT PRIMARY KEY,
	title    TEXT NOT NULL,
	lesson   TEXT NOT NULL,
	language TEXT NOT NULL,
	updated  INTEGER NOT NULL
);

CREATE TABLE messages (
	position INTEGER PRIMARY KEY AUTOINCREMENT,
	thread   TEXT NOT NULL REFERENCES threads(id) ON DELETE CASCADE,
	id       TEXT NOT NULL,
	role     TEXT NOT NULL,
	text     TEXT NOT NULL,
	at       INTEGER NOT NULL,
	spoken   INTEGER NOT NULL,
	error    TEXT NOT NULL,
	provider TEXT NOT NULL
);
CREATE INDEX messages_by_thread ON messages (thread, position);
