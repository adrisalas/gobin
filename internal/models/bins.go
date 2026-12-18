package models

import (
	"database/sql"
	"errors"
	"time"
	"uuid"
)

type Bin struct {
	ID      uuid.UUID
	Title   string
	Content string
	Created time.Time
	Expires time.Time
}

type BinModel struct {
	DB *sql.DB
}

func (m *BinModel) Insert(title string, content string, daysToExpire int) (uuid.UUID, error) {
	stmt := `INSERT INTO bins (id, title, content, created, expires)
	VALUES (uuidv7(), $1, $2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP + make_interval(days => $3))
	RETURNING id`

	var id uuid.UUID
	err := m.DB.QueryRow(stmt, title, content, daysToExpire).Scan(&id)
	if err != nil {
		return uuid.Nil(), err
	}
	return id, nil
}

func (m *BinModel) Get(id uuid.UUID) (Bin, error) {
	var bin Bin

	err := m.DB.QueryRow(`SELECT id, title, content, created, expires FROM bins 
	WHERE expires > CURRENT_TIMESTAMP AND id = $1`, id).Scan(&bin.ID, &bin.Title, &bin.Content, &bin.Created, &bin.Expires)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return Bin{}, ErrNoRecord
		default:
			return Bin{}, err
		}
	}

	return bin, nil
}

func (m *BinModel) Latest() ([]Bin, error) {
	stmt := `SELECT id, title, content, created, expires FROM bins 
	WHERE expires > CURRENT_TIMESTAMP
	ORDER BY id DESC
	LIMIT 10`

	rows, err := m.DB.Query(stmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bins []Bin

	for rows.Next() {
		var b Bin
		err = rows.Scan(&b.ID, &b.Title, &b.Content, &b.Created, &b.Expires)
		if err != nil {
			return nil, err
		}
		bins = append(bins, b)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return bins, nil
}
