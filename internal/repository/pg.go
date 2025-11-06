package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

const (
	DEPOSIT  = "DEPOSIT"
	WITHDRAW = "WITHDRAW"
)

type Repo struct{ db *sql.DB }

func New(db *sql.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	var err error

	query := `SELECT balance FROM wallets WHERE id = $1`

	var bal int64
	if err = r.db.QueryRowContext(ctx, query, walletID).Scan(&bal); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errors.New("wallet not found")
		}

		return 0, err
	}

	return bal, err
}

func (r *Repo) ApplyOperation(ctx context.Context, walletID uuid.UUID, opType string, amount int64) (int64, error) {
	var err error

	var tx *sql.Tx
	if tx, err = r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable}); err != nil {
		return 0, err
	}
	defer func(tx *sql.Tx) {
		if err = tx.Rollback(); err != nil {
			return
		}
	}(tx)

	query := `SELECT balance FROM wallets WHERE id=$1 FOR UPDATE`

	var bal int64
	if err = tx.QueryRowContext(ctx, query, walletID).Scan(&bal); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			queryInsert := `INSERT INTO wallets (id, balance) VALUES ($1, $2)`

			if _, err = tx.ExecContext(ctx, queryInsert, walletID, 0); err != nil {
				return 0, err
			}

			bal = 0
		}

		return 0, err
	}

	if opType == DEPOSIT {
		bal += amount
	} else if opType == WITHDRAW {
		if bal < amount {
			return 0, errors.New("insufficient funds")
		}

		bal -= amount
	} else {
		return 0, errors.New("unknown operation")
	}

	queryUpdate := `UPDATE wallets SET balance=$1, updated_at=$2 WHERE id=$3`

	if _, err = tx.ExecContext(ctx, queryUpdate, bal, time.Now().UTC(), walletID); err != nil {
		return 0, err
	}

	if err = tx.Commit(); err != nil {
		return 0, err
	}

	return bal, nil
}
