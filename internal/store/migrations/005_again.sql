-- Questions of finished lessons that were asked again, oldest first. question is a hash of it, day is that of where the learner lives.
CREATE TABLE again (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	lesson   TEXT NOT NULL,
	question TEXT NOT NULL,
	day      TEXT NOT NULL,
	passed   INTEGER NOT NULL
);
