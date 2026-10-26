package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

const uniqueViolation = "23505"

func (p *Postgres) CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error) {
	sql := `insert into users (email, password_hash) values ($1, $2) returning id`

	var id int

	err := transaction.TryExtractTX(ctx).QueryRow(ctx, sql, email, passwordHash).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return domain.User{}, fmt.Errorf("user %q: %w", email, domain.ErrEmailTaken)
		}

		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return domain.User{ID: id, Email: email, PasswordHash: passwordHash}, nil
}

func (p *Postgres) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	sql := `select id, email, password_hash, disabled_at is not null from users where email = $1`

	var user domain.User

	err := transaction.TryExtractTX(ctx).QueryRow(ctx, sql, email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Disabled)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user %q: %w", email, domain.ErrNotFound)
		}

		return domain.User{}, fmt.Errorf("query user by email: %w", err)
	}

	return user, nil
}

func (p *Postgres) CreateSession(ctx context.Context, session domain.Session) error {
	sql := `insert into sessions (token_hash, user_id, expires_at) values ($1, $2, $3)`

	if _, err := transaction.TryExtractTX(ctx).Exec(ctx, sql, session.TokenHash, session.UserID, session.ExpiresAt); err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	return nil
}

func (p *Postgres) UserBySession(ctx context.Context, tokenHash string) (domain.User, error) {
	sql := `select u.id, u.email, u.password_hash, u.disabled_at is not null
		from sessions s
		join users u on u.id = s.user_id
		where s.token_hash = $1 and s.expires_at > $2`

	var user domain.User

	err := transaction.TryExtractTX(ctx).QueryRow(ctx, sql, tokenHash, time.Now()).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Disabled)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUnauthorized
		}

		return domain.User{}, fmt.Errorf("query user by session: %w", err)
	}

	return user, nil
}

func (p *Postgres) DeleteSession(ctx context.Context, tokenHash string) error {
	if _, err := transaction.TryExtractTX(ctx).Exec(ctx, `delete from sessions where token_hash = $1`, tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

func (p *Postgres) DeleteExpiredSessions(ctx context.Context) error {
	if _, err := transaction.TryExtractTX(ctx).Exec(ctx, `delete from sessions where expires_at <= $1`, time.Now()); err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}

	return nil
}

func (p *Postgres) DeleteUserSessions(ctx context.Context, userID int) error {
	if _, err := transaction.TryExtractTX(ctx).Exec(ctx, `delete from sessions where user_id = $1`, userID); err != nil {
		return fmt.Errorf("delete user sessions: %w", err)
	}

	return nil
}

func (p *Postgres) SetUserPassword(ctx context.Context, email, passwordHash string) (int, error) {
	sql := `update users set password_hash = $2 where email = $1 returning id`

	return p.updateUser(ctx, "set user password", sql, email, passwordHash)
}

func (p *Postgres) SetUserDisabled(ctx context.Context, email string, disabled bool) (int, error) {
	sql := `update users
		set disabled_at = case when $2 then coalesce(disabled_at, now()) end
		where email = $1
		returning id`

	return p.updateUser(ctx, "set user disabled", sql, email, disabled)
}

func (p *Postgres) Users(ctx context.Context) ([]domain.User, error) {
	sql := `select id, email, disabled_at is not null, created_at from users order by id`

	rows, err := transaction.TryExtractTX(ctx).Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}

	defer rows.Close()

	var users []domain.User

	for rows.Next() {
		var user domain.User

		if err := rows.Scan(&user.ID, &user.Email, &user.Disabled, &user.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}

func (p *Postgres) updateUser(ctx context.Context, action, sql string, email string, value any) (int, error) {
	var id int

	err := transaction.TryExtractTX(ctx).QueryRow(ctx, sql, email, value).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("user %q: %w", email, domain.ErrNotFound)
		}

		return 0, fmt.Errorf("%s: %w", action, err)
	}

	return id, nil
}
