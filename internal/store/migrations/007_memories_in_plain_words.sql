-- What the learner reads first is in plain words now, and the models and the books are memories of their own. One that the learner changed stays as it is.
INSERT OR IGNORE INTO memories (id, title, body, category, enabled)
	SELECT 'books', 'Books for what comes after', 'The course goes up to upper-intermediate. Leave expert topics to these, by linking to them: CS:APP, OSTEP and xv6, Crafting Interpreters, Nand2Tetris, Ginger Bill''s allocator series, Effective Modern C++.', 'project', enabled FROM memories WHERE id = 'ceiling' AND title = 'Up to upper-intermediate' AND body = 'Leave expert topics to these, by linking to them: CS:APP, OSTEP and xv6, Crafting Interpreters, Nand2Tetris, Ginger Bill''s allocator series, Effective Modern C++.';
INSERT OR IGNORE INTO memories (id, title, body, category, enabled)
	SELECT 'bridge', 'The practical bridge', 'Bring in CMake and Make, compiling and linking, debugging, sanitizers, profiling, memory alignment, cache-friendly code and testing in larger codebases whenever they fit.', 'project', enabled FROM memories WHERE id = 'practical' AND title = 'The practical bridge matters' AND body = 'Bring in CMake and Make, compiling and linking, debugging, sanitizers, profiling, memory alignment, cache-friendly code and testing in larger codebases whenever they fit.';
INSERT OR IGNORE INTO memories (id, title, body, category, enabled)
	SELECT 'models', 'The models behind the tutor', 'The tutor runs on local models by default (Qwen4 35B-A3B through llama-server, Freya for hearing, Kokoro for speaking) and can be switched to Opus 5.6 through Claude Code. Either way it guides and never hands over the solution.', 'project', enabled FROM memories WHERE id = 'guide' AND title = 'Guide, do not solve' AND body = 'The tutor runs on local models by default (Qwen4 35B-A3B through llama-server, Freya for hearing, Kokoro for speaking) and can be switched to Opus 5.6 through Claude Code. Either way it guides and never hands over the solution.';

CREATE TEMP TABLE reworded (id TEXT PRIMARY KEY, title TEXT, body TEXT, was_title TEXT, was_body TEXT);
INSERT INTO reworded VALUES
	('languages', 'C and C++ only', 'Teach me C and C++, and no other language.', 'C and C++ only', 'The course teaches C and C++ and no other language.'),
	('ceiling', 'Not too far', 'Take me to a good middle level. When something is for experts, tell me so and name a book I can read later.', 'Up to upper-intermediate', 'Leave expert topics to these, by linking to them: CS:APP, OSTEP and xv6, Crafting Interpreters, Nand2Tetris, Ginger Bill''s allocator series, Effective Modern C++.'),
	('practical', 'Show me the real work too', 'Whenever it fits, also show me how programs are built, tested and repaired outside of a lesson.', 'The practical bridge matters', 'Bring in CMake and Make, compiling and linking, debugging, sanitizers, profiling, memory alignment, cache-friendly code and testing in larger codebases whenever they fit.'),
	('guide', 'Hints, not solutions', 'Give me hints and questions, and never the finished solution.', 'Guide, do not solve', 'The tutor runs on local models by default (Qwen4 35B-A3B through llama-server, Freya for hearing, Kokoro for speaking) and can be switched to Opus 5.6 through Claude Code. Either way it guides and never hands over the solution.');
DELETE FROM reworded WHERE NOT EXISTS (SELECT 1 FROM memories m WHERE m.id = reworded.id AND m.title = was_title AND m.body = was_body);
UPDATE memories SET title = (SELECT title FROM reworded r WHERE r.id = memories.id), body = (SELECT body FROM reworded r WHERE r.id = memories.id)
	WHERE id IN (SELECT id FROM reworded);
-- A history ends with what there is now.
INSERT INTO memory_versions (memory, at, how, title, body, category, enabled)
	SELECT id, CAST(strftime('%s', 'now') AS INTEGER) * 1000000000, 'changed', title, body, category, enabled FROM memories
	WHERE id IN (SELECT id FROM reworded) AND id IN (SELECT memory FROM memory_versions);
DROP TABLE reworded;
