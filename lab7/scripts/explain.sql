\set ON_ERROR_STOP on
\pset pager off

BEGIN;
CREATE TEMP TABLE users (
    id integer PRIMARY KEY,
    name text NOT NULL UNIQUE,
    age integer NOT NULL
);
CREATE TEMP TABLE user_events (
    user_id integer NOT NULL REFERENCES users(id)
);

INSERT INTO users (id, name, age)
SELECT i, 'explain-' || i, CASE WHEN i % 800 = 0 THEN 150 ELSE 18 + i % 60 END
FROM generate_series(1, 20000) AS i;

INSERT INTO user_events (user_id)
SELECT u.id FROM users u CROSS JOIN generate_series(1, 6)
WHERE u.id % 3 <> 0;

ANALYZE users;
ANALYZE user_events;

\echo 'N+1: 1 list request plus one request per matching user'
SELECT COUNT(*) AS matching_users, COUNT(*) + 1 AS total_requests
FROM users WHERE age >= 149;

\echo 'List query in the N+1 implementation'
EXPLAIN (ANALYZE, BUFFERS)
SELECT u.id, u.name, u.age FROM users u WHERE u.age >= 149 ORDER BY u.id;

\echo 'One of the per-user requests before adding the index'
EXPLAIN (ANALYZE, BUFFERS)
SELECT COUNT(*) FROM user_events WHERE user_id = 800;

CREATE INDEX idx_user_events_user_id ON user_events(user_id);
ANALYZE user_events;

\echo 'The same per-user request after adding the index'
EXPLAIN (ANALYZE, BUFFERS)
SELECT COUNT(*) FROM user_events WHERE user_id = 800;

\echo 'Aggregated API query (one request including all event counts)'
EXPLAIN (ANALYZE, BUFFERS)
SELECT u.id, u.name, u.age, COUNT(e.user_id)
FROM users u LEFT JOIN user_events e ON e.user_id = u.id
WHERE u.age >= 149
GROUP BY u.id
ORDER BY u.id;

ROLLBACK;
