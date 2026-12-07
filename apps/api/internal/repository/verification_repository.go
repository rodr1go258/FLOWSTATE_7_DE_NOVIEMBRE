package repository

import (
	"context"
	"errors"
	"time"

	"flowstate/api/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrVerificationNotFound = errors.New("verification not found")

type VerificationRepository interface {
	Create(ctx context.Context, userID, codeHash string, expiresAt time.Time) (string, error)
	GetPending(ctx context.Context, id string) (*model.EmailVerification, error)
	Consume(ctx context.Context, id, userID string, maxAttempts int) error
	IncrementAttempts(ctx context.Context, id string) error
}

// ponytail: raw pgx queries avoid the nullable consumed_at scan issue in the
// generated sqlc row for GetPendingVerification.
func NewVerificationRepository(pool *pgxpool.Pool) VerificationRepository {
	return &verificationRepo{pool: pool}
}

type verificationRepo struct{ pool *pgxpool.Pool }

func (r *verificationRepo) Create(ctx context.Context, userID, codeHash string, expiresAt time.Time) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Serialize requests for the same user so only the latest challenge stays active.
		if _, err := tx.Exec(ctx, `SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE email_verifications SET consumed_at = now() WHERE user_id = $1 AND consumed_at IS NULL`, userID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO email_verifications (user_id, code_hash, expires_at)
   VALUES ($1, $2, $3) RETURNING id`, userID, codeHash, expiresAt).Scan(&id)
	})
	return id, err
}

func (r *verificationRepo) GetPending(ctx context.Context, id string) (*model.EmailVerification, error) {
	var v model.EmailVerification
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, code_hash, expires_at, attempts
		 FROM email_verifications
		 WHERE id = $1 AND consumed_at IS NULL AND expires_at > now()`,
		id,
	).Scan(&v.ID, &v.UserID, &v.CodeHash, &v.ExpiresAt, &v.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrVerificationNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *verificationRepo) Consume(ctx context.Context, id, userID string, maxAttempts int) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Take the same locks in the same order as Create.
		if _, err := tx.Exec(ctx, `SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID); err != nil {
			return err
		}
		result, err := tx.Exec(ctx, `UPDATE email_verifications SET consumed_at = now()
   WHERE id = $1 AND user_id = $2 AND consumed_at IS NULL AND expires_at > clock_timestamp() AND attempts < $3`,
			id, userID, maxAttempts)
		if err != nil {
			return err
		}
		if result.RowsAffected() == 0 {
			return ErrVerificationNotFound
		}
		_, err = tx.Exec(ctx, `UPDATE users SET verified = TRUE WHERE id = $1 AND NOT verified`, userID)
		return err
	})
}

func (r *verificationRepo) IncrementAttempts(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE email_verifications SET attempts = attempts + 1 WHERE id = $1 AND consumed_at IS NULL AND expires_at > now()`, id)
	return err
}
