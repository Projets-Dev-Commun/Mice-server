package repository

import (
	"database/sql"
	"fmt"

	u "github.com/Projets-Dev-Commun/Mice-server/internal/utils"
)

type MsgRepo interface {
	GetUnreadMessagesByUsername(username string) ([]u.Message, error)
	StoreNewMessage(msg u.Message) int8
}

type msgRepoImpl struct {
	db *sql.DB
}

func NewMsgRepo(db *sql.DB) MsgRepo {
	return &msgRepoImpl{db: db}
}

func (r *msgRepoImpl) GetUnreadMessagesByUsername(username string) ([]u.Message, error) {
	if username == "" {
		return nil, fmt.Errorf("%w: Username cannot be empty", u.ErrBadRequest)
	}
	rows, err := r.db.Query(
		`SELECT * FROM messages WHERE target = ?`,
		username,
	)

	if err != nil {
		return nil, fmt.Errorf("Failed to retrive messages from DB: %w", err)
	}

	defer rows.Close()

	var msgs []u.Message
	for rows.Next() {
		var m u.Message
		err = rows.Scan(&m.ID, &m.Message, &m.Source, &m.Target)
		if err != nil {
			return nil, fmt.Errorf("Failed to scan row: %w", err)
		}
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("An error occured during msg parsing: %w", err)
	}

	return msgs, nil
}

func (r *msgRepoImpl) StoreNewMessage(msg u.Message) int8 {
	return 0
}
