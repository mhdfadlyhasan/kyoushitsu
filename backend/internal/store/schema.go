package store

import "fmt"

var migrations = []string{
	`
CREATE TABLE IF NOT EXISTS users (
	id            BIGSERIAL PRIMARY KEY,
	name          TEXT        NOT NULL,
	email         TEXT        NOT NULL UNIQUE,
	password_hash TEXT        NOT NULL,
	role          TEXT        NOT NULL CHECK (role IN ('super_admin', 'admin', 'teacher', 'student')),
	created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
`,
	`
CREATE UNIQUE INDEX IF NOT EXISTS users_email_normalized ON users (lower(email));
`,
	`
CREATE TABLE IF NOT EXISTS classes (
	id         BIGSERIAL PRIMARY KEY,
	name       TEXT        NOT NULL,
	teacher_id BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	join_code  TEXT        NOT NULL UNIQUE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
`,
	`
CREATE TABLE IF NOT EXISTS class_members (
	id        BIGSERIAL PRIMARY KEY,
	class_id  BIGINT      NOT NULL REFERENCES classes (id) ON DELETE CASCADE,
	user_id   BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	UNIQUE (class_id, user_id)
);
`,
	`
CREATE INDEX IF NOT EXISTS classes_teacher_id_idx ON classes (teacher_id);
`,
	`
CREATE INDEX IF NOT EXISTS class_members_user_id_idx ON class_members (user_id);
`,
	`
CREATE TABLE IF NOT EXISTS sessions (
	id         BIGSERIAL PRIMARY KEY,
	class_id   BIGINT      NOT NULL REFERENCES classes (id) ON DELETE CASCADE,
	status     TEXT        NOT NULL CHECK (status IN ('scheduled', 'live', 'ended')),
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	started_at TIMESTAMPTZ,
	ended_at   TIMESTAMPTZ
);
`,
	`
CREATE INDEX IF NOT EXISTS sessions_class_id_idx ON sessions (class_id);
`,
	`
CREATE TABLE IF NOT EXISTS notes (
	id         BIGSERIAL PRIMARY KEY,
	session_id BIGINT      NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
	teacher_id BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	body       TEXT        NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
`,
	`
CREATE INDEX IF NOT EXISTS notes_session_id_idx ON notes (session_id);
`,
}

// Migrate applies the database schema. It is safe to call on every boot.
func (s *Store) Migrate() error {
	for _, migration := range migrations {
		if _, err := s.DB.Exec(migration); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}
