package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestSaveCategoryList: the first save inserts, later ones must name the value
// they started from, and a save that lost the race writes nothing at all --
// neither the list nor the relabel it carried.
func TestSaveCategoryList(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)
	a, b := covUser(t, st, "A").ID, covUser(t, st, "B").ID
	e, err := st.CreateExpense(ctx, &Expense{Name: "x", Category: "Coffee", Amount: 100, SplitType: "EQUAL",
		ExpenseDate: "2026-01-10", Currency: "USD", PaidBy: a, AddedBy: a},
		[]ExpenseParticipant{{UserID: a, Amount: 50}, {UserID: b, Amount: -50}})
	if err != nil {
		t.Fatal(err)
	}
	stored := func() string {
		t.Helper()
		v, err := st.GetCategoryList(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if v := stored(); v != "" {
		t.Fatalf("list on a new database = %q, want none", v)
	}
	if _, err := st.SaveCategoryList(ctx, "", "one", nil); err != nil {
		t.Fatal(err)
	}
	everything := &Relabel{From: func(string) bool { return true }, To: "Lost"}
	for _, old := range []string{"", "zero"} {
		if _, err := st.SaveCategoryList(ctx, old, "two", everything); !errors.Is(err, ErrStaleCategoryList) {
			t.Errorf("save from %q = %v, want ErrStaleCategoryList", old, err)
		}
	}
	if got, err := st.GetExpense(ctx, e.ID); err != nil || got.Category != "Coffee" || stored() != "one" {
		t.Errorf("a refused save changed something: category %v, list %q (%v)", got, stored(), err)
	}
	if _, err := st.SaveCategoryList(ctx, "one", "two", nil); err != nil || stored() != "two" {
		t.Errorf("save from the current value: %v, list %q", err, stored())
	}
}

// TestSaveCategoryListRelabels: a relabel reaches every spelling the caller
// matches, in live, soft-deleted and collapsed rows, and nothing else; an
// expense somebody has open keeps its version, so their save still goes through.
func TestSaveCategoryListRelabels(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)
	a, b := covUser(t, st, "A").ID, covUser(t, st, "B").ID
	add := func(category string) *Expense {
		t.Helper()
		e, err := st.CreateExpense(ctx, &Expense{Name: category, Category: category, Amount: 100, SplitType: "EQUAL",
			ExpenseDate: "2026-01-10", Currency: "USD", PaidBy: a, AddedBy: a},
			[]ExpenseParticipant{{UserID: a, Amount: 50}, {UserID: b, Amount: -50}})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	live, spelled, deleted, collapsed := add("Café"), add("CAFÉ"), add("Café"), add("Café")
	add("Food")
	if err := st.SoftDeleteExpense(ctx, deleted.ID, a, deleted.Version); err != nil {
		t.Fatal(err)
	}
	if err := st.CollapseToHistorical(ctx, []HistoricalBatch{{
		Expense: &Expense{Name: "Historical Transactions", Category: "archive", Amount: 50, SplitType: "ARCHIVE",
			ExpenseDate: "2026-01-10", Currency: "USD", PaidBy: a, AddedBy: a},
		Participants: []ExpenseParticipant{{UserID: a, Amount: 50}, {UserID: b, Amount: -50}},
		OriginIDs:    []string{collapsed.ID},
	}}); err != nil {
		t.Fatal(err)
	}
	counts := func() string {
		t.Helper()
		m, err := st.CategoryCounts(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(m) // fmt prints maps in key order
	}
	if got, want := counts(), "map[CAFÉ:1 Café:3 Food:1 archive:1]"; got != want {
		t.Fatalf("CategoryCounts = %s, want %s", got, want)
	}
	n, err := st.SaveCategoryList(ctx, "", "list", &Relabel{
		From: func(c string) bool { return strings.ToLower(c) == "café" }, To: "Coffee"})
	if err != nil || n != 4 {
		t.Fatalf("relabel = %d, %v; want 4 expenses", n, err)
	}
	if got, want := counts(), "map[Coffee:4 Food:1 archive:1]"; got != want {
		t.Errorf("after the relabel CategoryCounts = %s, want %s", got, want)
	}
	for _, e := range []*Expense{live, spelled} {
		if got, err := st.GetExpense(ctx, e.ID); err != nil || got.Version != e.Version || got.UpdatedAt != e.UpdatedAt {
			t.Errorf("relabel touched version or updated_at of %s: %+v (%v)", e.ID, got, err)
		}
	}
}
