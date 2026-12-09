package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"miniserver/lab6/internal/user"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Users struct {
	db *sql.DB
}

func NewUsers(db *sql.DB) *Users {
	return &Users{db: db}
}

func (r *Users) List(ctx context.Context) ([]user.User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, age FROM users ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]user.User, 0)
	for rows.Next() {
		var record user.User
		if err := rows.Scan(&record.ID, &record.Name, &record.Age); err != nil {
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
	return scanUser(r.db.QueryRowContext(ctx,
		`INSERT INTO users (name, age, password_hash) VALUES ($1, $2, $3) RETURNING id, name, age`,
		name, age, passwordHash))
}

func (r *Users) Replace(ctx context.Context, id int, name string, age int) (user.User, error) {
	return scanUser(r.db.QueryRowContext(ctx,
		`UPDATE users SET name = $2, age = $3 WHERE id = $1 RETURNING id, name, age`, id, name, age))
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
