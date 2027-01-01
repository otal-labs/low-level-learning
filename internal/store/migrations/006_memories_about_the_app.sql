-- These three say how the app is made and not how its learner is taught. One that the learner put into another group stays there.
UPDATE memories SET category = 'project' WHERE category = 'tutor' AND id IN ('original', 'ticks', 'highlighting');
