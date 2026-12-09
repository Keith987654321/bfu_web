package postgres

import (
	"context"

	"miniserver/lab8/internal/user"
)

func (r *Users) Credentials(ctx context.Context, name string) (user.Credentials, error) {
	var credentials user.Credentials
	err := r.db.QueryRowContext(ctx,
		`SELECT id, COALESCE(password_hash, '') FROM users WHERE name = $1`, name).
		Scan(&credentials.UserID, &credentials.PasswordHash)
	return credentials, userError(err)
}

func (r *Users) SetInitialPassword(ctx context.Context, id int, hash string) (bool, error) {
	result, err := r.db.ExecContext(ctx,
		`UPDATE users SET password_hash = $2 WHERE id = $1 AND password_hash IS NULL`, id, hash)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}
