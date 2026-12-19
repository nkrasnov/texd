package sqlite

import "github.com/nkrasnov/texd/internal/storage"

func (s *Store) AddSubscriber(email string) (bool, error) {
	res, err := s.db.Exec(`INSERT OR IGNORE INTO subscribers (email, created_at) VALUES (?, ?)`, email, nowUTC())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}

func (s *Store) ListSubscribers() ([]storage.Subscriber, error) {
	rows, err := s.db.Query(`SELECT id, email, created_at FROM subscribers ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := []storage.Subscriber{}
	for rows.Next() {
		var sub storage.Subscriber
		var createdAt string
		if err := rows.Scan(&sub.ID, &sub.Email, &createdAt); err != nil {
			return nil, err
		}
		if sub.CreatedAt, err = parseTime(createdAt); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, rows.Err()
}
