package store

import "context"

// CumulatedBalance is a per-friend, per-currency net across all groups + direct.
type CumulatedBalance struct {
	FriendID int64
	Currency string
	Amount   int64 // >0 friend owes you; <0 you owe friend
}

// scanBalances reads balance_view rows.
func scanBalances(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
	Close() error
}) ([]Balance, error) {
	defer rows.Close()
	var out []Balance
	for rows.Next() {
		var b Balance
		if err := rows.Scan(&b.UserID, &b.FriendID, &b.GroupID, &b.Currency, &b.Amount); err != nil { // cov:ignore store-fault: a scan of NOT NULL columns fails only on a broken database
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// CumulatedBalances returns each friend's net per currency for a user, summed
// across all direct balances and non-archived groups (per-currency, never
// cross-summed). Archived groups leave the aggregate totals; their own debt is
// still visible per-group via UserGroupNets/GroupBalances.
func (s *Store) CumulatedBalances(ctx context.Context, userID int64) ([]CumulatedBalance, error) {
	rows, err := s.DB.QueryContext(ctx, s.rebind(
		`SELECT friend_id, currency, SUM(amount) AS amount
		 FROM balance_view WHERE user_id = ?
		   AND (group_id IS NULL OR group_id NOT IN (SELECT id FROM groups WHERE archived_at IS NOT NULL))
		 GROUP BY friend_id, currency
		 HAVING SUM(amount) <> 0
		 ORDER BY friend_id, currency`), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CumulatedBalance
	for rows.Next() {
		var c CumulatedBalance
		if err := rows.Scan(&c.FriendID, &c.Currency, &c.Amount); err != nil { // cov:ignore store-fault: a scan of NOT NULL columns fails only on a broken database
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// FriendBalance returns the per-currency net between a user and one friend
// (direct + all shared non-archived groups combined; archived groups excluded).
func (s *Store) FriendBalance(ctx context.Context, userID, friendID int64) ([]CumulatedBalance, error) {
	rows, err := s.DB.QueryContext(ctx, s.rebind(
		`SELECT friend_id, currency, SUM(amount) AS amount
		 FROM balance_view WHERE user_id = ? AND friend_id = ?
		   AND (group_id IS NULL OR group_id NOT IN (SELECT id FROM groups WHERE archived_at IS NOT NULL))
		 GROUP BY friend_id, currency
		 HAVING SUM(amount) <> 0
		 ORDER BY currency`), userID, friendID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CumulatedBalance
	for rows.Next() {
		var c CumulatedBalance
		if err := rows.Scan(&c.FriendID, &c.Currency, &c.Amount); err != nil { // cov:ignore store-fault: a scan of NOT NULL columns fails only on a broken database
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GroupBalances returns the raw per-pair balances within a group.
func (s *Store) GroupBalances(ctx context.Context, groupID int64) ([]Balance, error) {
	rows, err := s.DB.QueryContext(ctx, s.rebind(
		`SELECT user_id, friend_id, group_id, currency, amount
		 FROM balance_view WHERE group_id = ? AND amount <> 0
		 ORDER BY currency, user_id, friend_id`), groupID)
	if err != nil {
		return nil, err
	}
	return scanBalances(rows)
}

// UserGroupBalances returns one user's balances vs each other member of a group.
func (s *Store) UserGroupBalances(ctx context.Context, groupID, userID int64) ([]Balance, error) {
	rows, err := s.DB.QueryContext(ctx, s.rebind(
		`SELECT user_id, friend_id, group_id, currency, amount
		 FROM balance_view WHERE group_id = ? AND user_id = ? AND amount <> 0
		 ORDER BY currency, friend_id`), groupID, userID)
	if err != nil {
		return nil, err
	}
	return scanBalances(rows)
}

// GroupMemberCounts returns the member count of every group the user belongs to.
func (s *Store) GroupMemberCounts(ctx context.Context, userID int64) (map[int64]int, error) {
	rows, err := s.DB.QueryContext(ctx, s.rebind(
		`SELECT group_id, COUNT(*) FROM group_users
		 WHERE group_id IN (SELECT group_id FROM group_users WHERE user_id = ?)
		 GROUP BY group_id`), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]int{}
	for rows.Next() {
		var gid int64
		var n int
		if err := rows.Scan(&gid, &n); err != nil { // cov:ignore store-fault: a scan of NOT NULL columns fails only on a broken database
			return nil, err
		}
		out[gid] = n
	}
	return out, rows.Err()
}

// AllGroupMemberCounts returns the member count of every group, for the admin
// console's group list.
func (s *Store) AllGroupMemberCounts(ctx context.Context) (map[int64]int, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT group_id, COUNT(*) FROM group_users GROUP BY group_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]int{}
	for rows.Next() {
		var gid int64
		var n int
		if err := rows.Scan(&gid, &n); err != nil { // cov:ignore store-fault: a scan of NOT NULL columns fails only on a broken database
			return nil, err
		}
		out[gid] = n
	}
	return out, rows.Err()
}

// UserGroupNets returns the user's net position per group per currency in one
// pass over balance_view (groups list page).
func (s *Store) UserGroupNets(ctx context.Context, userID int64) (map[int64]map[string]int64, error) {
	rows, err := s.DB.QueryContext(ctx, s.rebind(
		`SELECT group_id, currency, SUM(amount) FROM balance_view
		 WHERE user_id = ? AND group_id IS NOT NULL
		 GROUP BY group_id, currency`), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]map[string]int64{}
	for rows.Next() {
		var gid int64
		var cur string
		var amt int64
		if err := rows.Scan(&gid, &cur, &amt); err != nil { // cov:ignore store-fault: a scan of NOT NULL columns fails only on a broken database
			return nil, err
		}
		if out[gid] == nil {
			out[gid] = map[string]int64{}
		}
		out[gid][cur] += amt
	}
	return out, rows.Err()
}

// SpendRow is one person's part of a group's ledger in one currency, split type
// and category. Paid is the full amount of what they paid for; Share is their
// part of the cost. Paid - Share is what the row adds to their balance.
type SpendRow struct {
	Currency  string
	SplitType string
	Category  string
	UserID    int64
	Paid      int64
	Share     int64
}

// GroupSpending totals a group's live ledger per person, currency, split type
// and category, for the group page's summary. It reads the expenses themselves
// rather than balance_view, which is what lets the page check one against the
// other.
//
// A collapsed entry (ARCHIVE) carries only what its rows left owing, not what
// was spent, so it is replaced here by the rows it stands for, read from the
// archive tables. A collapse can swallow an earlier one, hence the recursion.
// Rows whose entry has been deleted no longer count, like any deleted expense.
//
// The payer's stored row is amount minus their share and everyone else's is
// their share negated; Share undoes both.
func (s *Store) GroupSpending(ctx context.Context, groupID int64) ([]SpendRow, error) {
	rows, err := s.DB.QueryContext(ctx, s.rebind(
		`WITH RECURSIVE collapsed(id) AS (
		     SELECT id FROM expenses
		     WHERE group_id = ? AND split_type = 'ARCHIVE' AND deleted_at IS NULL
		     UNION
		     SELECT a.id FROM archived_expenses a
		     JOIN collapsed c ON a.archive_expense_id = c.id
		     WHERE a.split_type = 'ARCHIVE'
		 ), ledger AS (
		     SELECT id, category, amount, split_type, currency, paid_by FROM expenses
		     WHERE group_id = ? AND split_type <> 'ARCHIVE' AND deleted_at IS NULL
		     UNION ALL
		     SELECT id, category, amount, split_type, currency, paid_by FROM archived_expenses
		     WHERE archive_expense_id IN (SELECT id FROM collapsed) AND split_type <> 'ARCHIVE'
		 ), parts AS (
		     SELECT expense_id, user_id, amount FROM expense_participants
		     WHERE expense_id IN (SELECT id FROM ledger)
		     UNION ALL
		     SELECT expense_id, user_id, amount FROM archived_expense_participants
		     WHERE expense_id IN (SELECT id FROM ledger)
		 ), entries AS (
		     SELECT currency, split_type, category, paid_by AS user_id, amount AS paid, 0 AS share
		     FROM ledger
		     UNION ALL
		     SELECT l.currency, l.split_type, l.category, p.user_id, 0,
		            CASE WHEN p.user_id = l.paid_by THEN l.amount - p.amount ELSE -p.amount END
		     FROM ledger l JOIN parts p ON p.expense_id = l.id
		 )
		 SELECT currency, split_type, category, user_id, SUM(paid), SUM(share)
		 FROM entries
		 GROUP BY currency, split_type, category, user_id
		 ORDER BY currency, split_type, category, user_id`), groupID, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SpendRow
	for rows.Next() {
		var r SpendRow
		if err := rows.Scan(&r.Currency, &r.SplitType, &r.Category, &r.UserID, &r.Paid, &r.Share); err != nil { // cov:ignore store-fault: a scan of NOT NULL columns fails only on a broken database
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
