package db

import (
	"database/sql"
	"errors"
	"fmt"
	"goMod/model"
	"time"
)

type TokenRepository interface {
	SaveToken(userId int64, tokenHash string, expiresAt time.Time) (*model.Token, error)
	GetByTokenHash(tokenHash string) (*model.Token, error)
	RevokeToken(tokenHash string) error
	RevokeAllUserTokens(userId int64) error
	RotateToken(oldTokenHash string, userId int64, newTokenHash string, newExpiresAt time.Time) (*model.Token, error)
}

type TokenRepositoryImpl struct {
	db *sql.DB
}

func NewTokenRepository(db *sql.DB) TokenRepository {
	return &TokenRepositoryImpl{
		db: db,
	}
}

func (t *TokenRepositoryImpl) SaveToken(
	userId int64,
	tokenHash string,
	expiresAt time.Time,
) (*model.Token, error) {
	query := `
		INSERT INTO tokens (user_id, token_hash, expires_at, revoked)
		VALUES (?, ?, ?, FALSE)
	`

	result, err := t.db.Exec(query, userId, tokenHash, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("save token: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get saved token ID: %w", err)
	}

	return &model.Token{
		Id:        id,
		UserId:    userId,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		Revoked:   false,
	}, nil
}

func (t *TokenRepositoryImpl) GetByTokenHash(tokenHash string) (*model.Token, error) {
	query := `
		SELECT id, user_id, token_hash, expires_at, revoked, created_at, updated_at
		FROM tokens
		WHERE token_hash = ?
	`

	token := &model.Token{}
	err := t.db.QueryRow(query, tokenHash).Scan(
		&token.Id,
		&token.UserId,
		&token.TokenHash,
		&token.ExpiresAt,
		&token.Revoked,
		&token.CreatedAt,
		&token.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("fetch token by hash: %w", err)
	}

	return token, nil
}

func (t *TokenRepositoryImpl) RevokeToken(tokenHash string) error {
	query := `
		UPDATE tokens
		SET revoked = TRUE, updated_at = NOW()
		WHERE token_hash = ?
	`

	result, err := t.db.Exec(query, tokenHash)
	if err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("revoke token rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (t *TokenRepositoryImpl) RevokeAllUserTokens(userId int64) error {
	query := `
		UPDATE tokens
		SET revoked = TRUE, updated_at = NOW()
		WHERE user_id = ? AND revoked = FALSE
	`

	if _, err := t.db.Exec(query, userId); err != nil {
		return fmt.Errorf("revoke all user tokens: %w", err)
	}

	return nil
}

func (t *TokenRepositoryImpl) RotateToken(
	oldTokenHash string,
	userId int64,
	newTokenHash string,
	newExpiresAt time.Time,
) (*model.Token, error) {
	tx, err := t.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin token rotation transaction: %w", err)
	}
	defer tx.Rollback()

	revokeQuery := `
		UPDATE tokens
		SET revoked = TRUE, updated_at = NOW()
		WHERE token_hash = ? AND user_id = ? AND revoked = FALSE AND expires_at > ?
	`

	result, err := tx.Exec(revokeQuery, oldTokenHash, userId, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("revoke old refresh token: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("check revoked token rows: %w", err)
	}
	if rowsAffected == 0 {
		return nil, sql.ErrNoRows
	}

	insertQuery := `
		INSERT INTO tokens (user_id, token_hash, expires_at, revoked)
		VALUES (?, ?, ?, FALSE)
	`

	insertResult, err := tx.Exec(insertQuery, userId, newTokenHash, newExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("insert rotated refresh token: %w", err)
	}

	id, err := insertResult.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get rotated token ID: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit token rotation transaction: %w", err)
	}

	return &model.Token{
		Id:        id,
		UserId:    userId,
		TokenHash: newTokenHash,
		ExpiresAt: newExpiresAt,
		Revoked:   false,
	}, nil
}
