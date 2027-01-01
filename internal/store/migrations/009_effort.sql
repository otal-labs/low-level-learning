-- How long the tutor of a conversation thinks before it answers. Empty is the usual.
ALTER TABLE threads ADD COLUMN effort TEXT NOT NULL DEFAULT '';
