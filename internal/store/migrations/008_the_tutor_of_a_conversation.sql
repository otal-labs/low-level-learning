-- Who answers in a conversation, as in the settings: local, claude or anthropic, and the model's ID. Empty until something is asked, and for
-- one that nobody answered: it goes on with the tutor that new conversations begin with.
ALTER TABLE threads ADD COLUMN provider TEXT NOT NULL DEFAULT '';
ALTER TABLE threads ADD COLUMN model TEXT NOT NULL DEFAULT '';

-- The others go on with whoever answered last. These are all the names that answers were kept under so far.
CREATE TEMP TABLE answered (name TEXT PRIMARY KEY, provider TEXT, model TEXT);
INSERT INTO answered VALUES
	('Local tutor', 'local', ''),
	('Opus 5.6', 'claude', 'claude-opus-5-6'),
	('Sonnet 5.6', 'claude', 'claude-sonnet-5-6'),
	('Haiku 5.5', 'claude', 'claude-haiku-5-5'),
	('Opus 5.6 (API)', 'anthropic', 'claude-opus-5-6'),
	('Sonnet 5.6 (API)', 'anthropic', 'claude-sonnet-5-6'),
	('Haiku 5.5 (API)', 'anthropic', 'claude-haiku-5-5');
UPDATE threads SET (provider, model) = (SELECT a.provider, a.model FROM messages m JOIN answered a ON a.name = m.provider
		WHERE m.thread = threads.id ORDER BY m.position DESC LIMIT 1)
	WHERE EXISTS (SELECT 1 FROM messages m JOIN answered a ON a.name = m.provider WHERE m.thread = threads.id);
DROP TABLE answered;
