package sqlite

import (
	"strings"

	"github.com/nkrasnov/texd/internal/storage"
)

const defaultVisitLimit = 1000

func (s *Store) CreateVisit(v storage.Visit) error {
	_, err := s.db.Exec(`INSERT INTO visits (ip, path, referrer, user_agent, created_at) VALUES (?, ?, ?, ?, ?)`,
		v.IP, v.Path, v.Referrer, v.UserAgent, formatTime(v.CreatedAt))
	return err
}

func (s *Store) ListVisits(f storage.VisitFilter) ([]storage.Visit, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = defaultVisitLimit
	}

	q := `SELECT id, ip, path, referrer, user_agent, created_at FROM visits`
	var conds []string
	var args []any
	if f.IP != "" {
		conds = append(conds, `ip LIKE ?`)
		args = append(args, "%"+f.IP+"%")
	}
	if f.From != nil {
		conds = append(conds, `created_at >= ?`)
		args = append(args, formatTime(*f.From))
	}
	if f.To != nil {
		conds = append(conds, `created_at < ?`)
		args = append(args, formatTime(*f.To))
	}
	if len(conds) > 0 {
		q += ` WHERE ` + strings.Join(conds, ` AND `)
	}
	q += ` ORDER BY id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	visits := []storage.Visit{}
	for rows.Next() {
		var v storage.Visit
		var createdAt string
		if err := rows.Scan(&v.ID, &v.IP, &v.Path, &v.Referrer, &v.UserAgent, &createdAt); err != nil {
			return nil, err
		}
		if v.CreatedAt, err = parseTime(createdAt); err != nil {
			return nil, err
		}
		visits = append(visits, v)
	}
	return visits, rows.Err()
}
