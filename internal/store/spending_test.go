package store

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/hafio/gosplit/internal/balance"
)

// TestGroupSpending pins what the group summary is built from: full amounts for
// the payer, everyone's own share, one row per currency, split type and
// category -- and only this group's live rows. Collapsing history, and then
// collapsing the collapsed entry, changes none of it, because the archived rows
// are read in the entry's place; deleting that entry drops them.
func TestGroupSpending(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)
	a, b, c := covUser(t, st, "A").ID, covUser(t, st, "B").ID, covUser(t, st, "C").ID
	group := func(name string) sql.NullInt64 {
		t.Helper()
		g, err := st.CreateGroup(ctx, &Group{Name: name, CreatedBy: a})
		if err != nil {
			t.Fatal(err)
		}
		return sql.NullInt64{Int64: g.ID, Valid: true}
	}
	trip, other := group("Trip"), group("Other")
	add := func(gid sql.NullInt64, category, splitType, cur string, amount, payer int64, parts ...ExpenseParticipant) *Expense {
		t.Helper()
		e, err := st.CreateExpense(ctx, &Expense{
			Name: category, Category: category, Amount: amount, SplitType: splitType,
			ExpenseDate: "2026-01-10", Currency: cur, PaidBy: payer, AddedBy: payer, GroupID: gid,
		}, parts)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	// A pays for all three; B pays something only C used; C pays in EUR for A and C.
	dinner := add(trip, "Food", "EQUAL", "USD", 900, a,
		ExpenseParticipant{UserID: a, Amount: 600}, ExpenseParticipant{UserID: b, Amount: -300}, ExpenseParticipant{UserID: c, Amount: -300})
	taxi := add(trip, "Fuel", "EXACT", "USD", 400, b,
		ExpenseParticipant{UserID: b, Amount: 400}, ExpenseParticipant{UserID: c, Amount: -400})
	add(trip, "Food", "EQUAL", "EUR", 500, c,
		ExpenseParticipant{UserID: c, Amount: 250}, ExpenseParticipant{UserID: a, Amount: -250})
	settled := add(trip, "settlement", "SETTLEMENT", "USD", 100, b,
		ExpenseParticipant{UserID: b, Amount: 100}, ExpenseParticipant{UserID: a, Amount: -100})
	// None of these belong: a deleted expense, another group's, a direct one.
	pair := []ExpenseParticipant{{UserID: a, Amount: 50}, {UserID: b, Amount: -50}}
	gone := add(trip, "Food", "EQUAL", "USD", 100, a, pair...)
	if err := st.SoftDeleteExpense(ctx, gone.ID, a, gone.Version); err != nil {
		t.Fatal(err)
	}
	add(other, "Food", "EQUAL", "USD", 100, a, pair...)
	add(sql.NullInt64{}, "Food", "EQUAL", "USD", 100, a, pair...)

	check := func(when string, want []SpendRow) {
		t.Helper()
		got, err := st.GroupSpending(ctx, trip.Int64)
		if err != nil {
			t.Fatalf("%s: %v", when, err)
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("%s: GroupSpending =\n%v\nwant\n%v", when, got, want)
		}
	}
	eur := []SpendRow{
		{"EUR", "EQUAL", "Food", a, 0, 250},
		{"EUR", "EQUAL", "Food", c, 500, 250},
	}
	all := append(append([]SpendRow{}, eur...),
		SpendRow{"USD", "EQUAL", "Food", a, 900, 300},
		SpendRow{"USD", "EQUAL", "Food", b, 0, 300},
		SpendRow{"USD", "EQUAL", "Food", c, 0, 300},
		SpendRow{"USD", "EXACT", "Fuel", b, 400, 0},
		SpendRow{"USD", "EXACT", "Fuel", c, 0, 400},
		SpendRow{"USD", "SETTLEMENT", "settlement", a, 0, 100},
		SpendRow{"USD", "SETTLEMENT", "settlement", b, 100, 0},
	)
	check("live rows", all)

	collapse := func(amount int64, parts []ExpenseParticipant, origins ...string) *Expense {
		t.Helper()
		e := &Expense{Name: "Historical Transactions", Category: "archive", Amount: amount, SplitType: "ARCHIVE",
			ExpenseDate: "2026-01-10", Currency: "USD", PaidBy: a, AddedBy: a, GroupID: trip}
		if err := st.CollapseToHistorical(ctx, []HistoricalBatch{{Expense: e, Participants: parts, OriginIDs: origins}}); err != nil {
			t.Fatal(err)
		}
		return e
	}
	first := collapse(500, []ExpenseParticipant{{UserID: a, Amount: 500}, {UserID: b, Amount: -200}, {UserID: c, Amount: -300}},
		dinner.ID, settled.ID)
	check("after a collapse", all)
	second := collapse(700, []ExpenseParticipant{{UserID: a, Amount: 500}, {UserID: b, Amount: 200}, {UserID: c, Amount: -700}},
		first.ID, taxi.ID)
	check("after collapsing the collapse", all)

	if err := st.SoftDeleteExpense(ctx, second.ID, a, InitialVersion); err != nil {
		t.Fatal(err)
	}
	check("after deleting the collapsed entry", eur)
}

// TestGroupSpendingMatchesBalanceView is the property the group page's check
// rests on: over every group of the golden scenario -- all split methods,
// settlements and conversions -- balances added up from the ledger equal the
// nets balance_view derives pair by pair.
func TestGroupSpendingMatchesBalanceView(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)
	seedGolden(t, st)
	for gi := range goldenGroups {
		gid := int64(gi + 1)
		spend, err := st.GroupSpending(ctx, gid)
		if err != nil {
			t.Fatal(err)
		}
		if len(spend) == 0 {
			t.Fatalf("group %d has no spending rows", gid)
		}
		entries := make([]balance.Entry, 0, len(spend))
		for _, r := range spend {
			entries = append(entries, balance.Entry{UserID: r.UserID, Currency: r.Currency, Category: r.Category, Paid: r.Paid, Share: r.Share})
		}
		bals, err := st.GroupBalances(ctx, gid)
		if err != nil {
			t.Fatal(err)
		}
		rows := make([]balance.Row, 0, len(bals))
		for _, b := range bals {
			rows = append(rows, balance.Row{UserID: b.UserID, FriendID: b.FriendID, Currency: b.Currency, Amount: b.Amount})
		}
		if bad := balance.Mismatches(balance.Summarize(entries), balance.Nets(balance.PairsFromRows(rows))); len(bad) != 0 {
			t.Errorf("group %d: ledger and balance_view disagree for %v", gid, bad)
		}
	}
}
