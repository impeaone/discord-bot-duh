package sqlite

import (
	"context"
	"database/sql"
	"errors"
)

type NicknamesRepository struct {
	db *sql.DB
}

func NewNicknamesRepository(db *sql.DB) *NicknamesRepository {
	return &NicknamesRepository{db: db}
}

func (repo *NicknamesRepository) GetSergeyNicknameByID(ctx context.Context, id int) (string, error) {
	query := `select nickname from nicknames where id = $1`

	var nickname string
	row := repo.db.QueryRowContext(ctx, query, id)

	err := row.Scan(&nickname)
	if err != nil {
		return "", err
	}

	return nickname, nil
}

func (repo *NicknamesRepository) GetSergeyNicknameRandom(ctx context.Context) (string, error) {
	if repo.db == nil {
		return "", errors.New("db is nil")
	}

	query := `select nickname from nicknames ORDER BY RANDOM() LIMIT 1`

	var nickname string
	row := repo.db.QueryRowContext(ctx, query)

	err := row.Scan(&nickname)
	if err != nil {
		return "", err
	}

	return nickname, nil
}
