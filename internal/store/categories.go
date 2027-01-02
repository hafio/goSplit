package store

import (
	"context"
	"database/sql"
	"errors"
)

// categoryListKey is the app_metadata row holding the category list. Its value
// is opaque here; internal/category owns the format.
const categoryListKey = "expense_categories"

// ErrStaleCategoryList is returned when the list changed between being read and
// being saved.
var ErrStaleCategoryList = errors.New("store: the category list was changed by someone else")

// GetCategoryList returns the stored list, or "" if none was ever saved.
func (s *Store) GetCategoryList(ctx context.Context) (string, error) {
	var v string
	err := s.DB.QueryRowContext(ctx, s.rebind(`SELECT value FROM app_metadata WHERE key = ?`), categoryListKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

// CategoryCounts returns how many expenses carry each stored category name, as
// spelled: live, soft-deleted and collapsed ones alike, which is exactly the set
// a Relabel rewrites.
func (s *Store) CategoryCounts(ctx context.Context) (map[string]int64, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT category, COUNT(*) FROM (
		     SELECT category FROM expenses UNION ALL SELECT category FROM archived_expenses
		 ) AS c GROUP BY category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var name string
		var n int64
		if err := rows.Scan(&name, &n); err != nil { // cov:ignore store-fault: a scan of NOT NULL columns fails only on a broken database
			return nil, err
		}
		out[name] = n
	}
	return out, rows.Err()
}

// Relabel rewrites the category of every expense whose stored one matches From.
// Matching happens in Go because the engines fold case differently (SQLite only
// for ASCII).
type Relabel struct {
	From func(category string) bool
	To   string
}

// SaveCategoryList replaces the stored list and applies relabel (nil for none) in
// one transaction, returning how many expenses were rewritten. old is the value
// the change was made from; if the row no longer holds it nothing is written and
// ErrStaleCategoryList is returned.
//
// A relabel leaves version and updated_at alone: it is not an edit of the
// expense, and must not fail or flag one somebody has open.
func (s *Store) SaveCategoryList(ctx context.Context, old, value string, relabel *Relabel) (int64, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	var res sql.Result
	if old == "" {
		res, err = tx.ExecContext(ctx, s.rebind(
			`INSERT INTO app_metadata (key, value) VALUES (?, ?) ON CONFLICT (key) DO NOTHING`), categoryListKey, value)
	} else {
		res, err = tx.ExecContext(ctx, s.rebind(
			`UPDATE app_metadata SET value = ? WHERE key = ? AND value = ?`), value, categoryListKey, old)
	}
	if err != nil { // cov:ignore store-fault: needs a failing database
		return 0, err
	}
	if n, err := res.RowsAffected(); err != nil { // cov:ignore store-fault: needs a failing database
		return 0, err
	} else if n == 0 {
		return 0, ErrStaleCategoryList
	}
	var changed int64
	if relabel != nil {
		for _, table := range []string{"expenses", "archived_expenses"} {
			n, err := s.relabelTx(ctx, tx, table, relabel)
			if err != nil { // cov:ignore store-fault: needs a failing database
				return 0, err
			}
			changed += n
		}
	}
	return changed, tx.Commit()
}

// relabelTx applies relabel to one table. table is a constant from the caller,
// never input.
func (s *Store) relabelTx(ctx context.Context, tx *sql.Tx, table string, relabel *Relabel) (int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT category FROM `+table)
	if err != nil { // cov:ignore store-fault: needs a failing database
		return 0, err
	}
	defer rows.Close()
	var from []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil { // cov:ignore store-fault: a scan of NOT NULL columns fails only on a broken database
			return 0, err
		}
		if name != relabel.To && relabel.From(name) {
			from = append(from, name)
		}
	}
	if err := rows.Err(); err != nil { // cov:ignore store-fault: needs a failing database
		return 0, err
	}
	// Closed before writing: the transaction has a single connection.
	_ = rows.Close()
	var changed int64
	for _, name := range from {
		res, err := tx.ExecContext(ctx, s.rebind(`UPDATE `+table+` SET category = ? WHERE category = ?`), relabel.To, name)
		if err != nil { // cov:ignore store-fault: needs a failing database
			return 0, err
		}
		n, err := res.RowsAffected()
		if err != nil { // cov:ignore store-fault: needs a failing database
			return 0, err
		}
		changed += n
	}
	return changed, nil
}
