package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"miniserver/lab7/internal/user"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Users struct {
	db *sql.DB
}

func NewUsers(db *sql.DB) *Users {
	return &Users{db: db}
}

func (r *Users) List(ctx context.Context, options user.ListOptions) ([]user.User, error) {
	query := `SELECT u.id, u.name, u.age FROM users u`
	if options.IncludeEventCount {
		query = `SELECT u.id, u.name, u.age, COUNT(e.user_id)
			FROM users u LEFT JOIN user_events e ON e.user_id = u.id`
	}
	var args []any
	if options.MinAge != 0 {
		query += ` WHERE u.age >= $1`
		args = append(args, options.MinAge)
	}
	if options.IncludeEventCount {
		query += ` GROUP BY u.id`
	}
	rows, err := r.db.QueryContext(ctx, query+` ORDER BY u.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]user.User, 0)
	for rows.Next() {
		var record user.User
		fields := []any{&record.ID, &record.Name, &record.Age}
		if options.IncludeEventCount {
			fields = append(fields, &record.EventCount)
		}
		if err := rows.Scan(fields...); err != nil {
			return nil, fmt.Errorf("scan users: %w", err)
		}
		users = append(users, record)
	}
	return users, rows.Err()
}

func (r *Users) Get(ctx context.Context, id int) (user.User, error) {
	return scanUser(r.db.QueryRowContext(ctx,
		`SELECT id, name, age FROM users WHERE id = $1`, id))
}

func (r *Users) Create(ctx context.Context, name string, age int, passwordHash string) (user.User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return user.User{}, fmt.Errorf("begin registration: %w", err)
	}
	defer tx.Rollback()

	record, err := scanUser(tx.QueryRowContext(ctx,
		`INSERT INTO users (name, age, password_hash) VALUES ($1, $2, $3) RETURNING id, name, age`,
		name, age, passwordHash))
	if err != nil {
		return user.User{}, fmt.Errorf("insert user: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO user_events (user_id, event_type) VALUES ($1, $2)`, record.ID, "registered"); err != nil {
		return user.User{}, fmt.Errorf("insert registration event: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return user.User{}, fmt.Errorf("commit registration: %w", err)
	}
	return record, nil
}

func (r *Users) Replace(ctx context.Context, id int, name string, age int) (user.User, error) {
	return r.Patch(ctx, id, user.Input{Name: &name, Age: &age})
}

func (r *Users) Patch(ctx context.Context, id int, input user.Input) (user.User, error) {
	return scanUser(r.db.QueryRowContext(ctx, `UPDATE users
		SET name = COALESCE($2::text, name), age = COALESCE($3::integer, age)
		WHERE id = $1 RETURNING id, name, age`, id, input.Name, input.Age))
}

func (r *Users) Delete(ctx context.Context, id int) error {
	_, err := scanUser(r.db.QueryRowContext(ctx,
		`DELETE FROM users WHERE id = $1 RETURNING id, name, age`, id))
	return err
}

func scanUser(row *sql.Row) (user.User, error) {
	var record user.User
	err := row.Scan(&record.ID, &record.Name, &record.Age)
	return record, userError(err)
}

func userError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return user.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_name_key" {
		return user.ErrDuplicateName
	}
	return err
}
