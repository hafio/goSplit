package httpapp

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/hafio/gosplit/internal/store"
)

const (
	summaryHeading  = "<h2>Summary</h2>"
	summaryMatches  = "The balances match the debts listed above."
	summaryMismatch = "These balances do not match the debts listed above."
	mismatchMark    = `aria-label="Does not match the debts listed above" title="Does not match the debts listed above">!</span>`
)

// summaryHarness is chainHarness (Bob paid the 100.00 Hotel for Alice and Bob,
// Carol the 100.00 Taxi for Bob and Carol) plus a 9.00 coffee Alice paid for all
// three: 209.00 spent, and Alice 44.00 and Bob 3.00 short of Carol's 47.00.
func summaryHarness(t *testing.T) *harness {
	t.Helper()
	h := chainHarness(t)
	_ = body(t, h.post("/expenses", url.Values{
		"name": {"Espresso"}, "amount": {"9.00"}, "currency": {"USD"}, "category": {"Coffee"},
		"date": {"2026-03-11"}, "method": {"EQUAL"}, "paid_by": {"1"},
		"group_id": {"1"}, "include_1": {"1"}, "include_2": {"1"}, "include_3": {"1"},
	}))
	return h
}

// groupCards builds group 1's summary against the debts its page would show.
func groupCards(h *harness, simplify bool) ([]summaryCard, bool) {
	ctx := context.Background()
	nc := h.app.newNameCache()
	return h.app.groupSummary(ctx, nc, 1, h.app.computeGroupSettlements(ctx, nc, 1, simplify))
}

// TestGroupSummary: the section totals the spending by person and by category,
// and its balances agree with the debts whether or not they are simplified.
func TestGroupSummary(t *testing.T) {
	h := summaryHarness(t)
	want := []summaryCard{{
		Currency: "USD", Total: 20900,
		People: []summaryPerson{
			{Name: "bob@example.com", Paid: 10000, Share: 10300, Balance: -300},
			{Name: "carol@example.com", Paid: 10000, Share: 5300, Balance: 4700},
			{Name: "Alice", Paid: 900, Share: 5300, Balance: -4400},
		},
		Categories: []summaryCategory{
			{Name: "general", Amount: 20000, Percent: "96%"},
			{Name: "Coffee", Amount: 900, Percent: "4%"},
		},
	}}
	for _, simplify := range []bool{true, false} {
		got, ok := groupCards(h, simplify)
		if !ok {
			t.Errorf("simplify %v: balances do not match the debts", simplify)
		}
		if fmt.Sprintf("%+v", got) != fmt.Sprintf("%+v", want) {
			t.Errorf("simplify %v: summary =\n%+v\nwant\n%+v", simplify, got, want)
		}
	}

	page := body(t, h.get("/groups/1"))
	for _, s := range []string{summaryHeading, "209.00 USD", "By category", "Coffee", "96%", "+47.00", "-44.00", summaryMatches} {
		if !strings.Contains(page, s) {
			t.Errorf("group page missing %q", s)
		}
	}
	for _, s := range []string{summaryMismatch, mismatchMark, "<th class=\"num\">Settled</th>"} {
		if strings.Contains(page, s) {
			t.Errorf("group page shows %q with matching debts and nothing settled", s)
		}
	}
	// Two levels, both closed: the total opens to the people, and the categories
	// open inside it -- so the outer section must not close before they start.
	if n := strings.Count(page, `<details class="adm-exp">`); n != 2 {
		t.Errorf("%d closed summary sections, want the total and the categories", n)
	}
	_, card, _ := strings.Cut(page, `<details class="adm-exp">`)
	card, _, _ = strings.Cut(card, "</details>")
	for _, s := range []string{"Total spent", "bob@example.com", "By category", "Coffee"} {
		if !strings.Contains(card, s) {
			t.Errorf("%q is not inside the collapsible total", s)
		}
	}
	// The feed's filters narrow the feed, never the summary.
	if page := body(t, h.get("/groups/1?q=Espresso")); !strings.Contains(page, "209.00 USD") {
		t.Error("filtering the feed changed the summary")
	}
}

// TestGroupSummarySurvivesSettlingAndCollapse: settling up is not spending -- it
// fills the Settled column and zeroes the balances, netting entries staying out
// of sight -- and collapsing the history afterwards loses none of the totals.
func TestGroupSummarySurvivesSettlingAndCollapse(t *testing.T) {
	h := summaryHarness(t)
	_ = body(t, h.post("/groups/1/settle", url.Values{"date": {"2026-03-12"}}))
	if n := countOf(t, h, `SELECT COUNT(*) FROM expenses WHERE split_type = 'NETTING'`); n == 0 {
		t.Fatal("fixture: settling the chain should have written netting entries")
	}
	settled, ok := groupCards(h, true)
	if !ok || len(settled) != 1 || settled[0].Total != 20900 || !settled[0].HasSettled {
		t.Fatalf("summary after settling = %+v (ok %v), want 209.00 spent and a settled column", settled, ok)
	}
	want := map[string]int64{"bob@example.com": 300, "carol@example.com": -4700, "Alice": 4400}
	for _, p := range settled[0].People {
		if p.Settled != want[p.Name] || p.Balance != 0 {
			t.Errorf("%s: settled %d balance %d, want %d and 0", p.Name, p.Settled, p.Balance, want[p.Name])
		}
	}
	if page := body(t, h.get("/groups/1")); !strings.Contains(page, "<th class=\"num\">Settled</th>") || !strings.Contains(page, summaryMatches) {
		t.Error("settled group page missing the Settled column or the matching check")
	}

	_ = body(t, h.post("/groups/1/collapse", url.Values{"before": {"2099-01-01"}}))
	if n := countOf(t, h, `SELECT COUNT(*) FROM expenses WHERE split_type <> 'ARCHIVE' AND deleted_at IS NULL`); n != 0 {
		t.Fatalf("fixture: %d rows survived the collapse", n)
	}
	collapsed, ok := groupCards(h, true)
	if !ok || fmt.Sprintf("%+v", collapsed) != fmt.Sprintf("%+v", settled) {
		t.Errorf("collapsing changed the summary (ok %v):\n%+v\nwant\n%+v", ok, collapsed, settled)
	}
}

// TestGroupSummaryFlagsMismatch: when the ledger and the debts disagree -- here
// a payer's own row was altered behind the app's back, which balance_view never
// reads -- the page says so and marks that person only, plus the total they are
// folded under.
func TestGroupSummaryFlagsMismatch(t *testing.T) {
	h := summaryHarness(t)
	if _, err := h.st.DB.Exec(`UPDATE expense_participants SET amount = amount + 100
		WHERE user_id = 2 AND expense_id = (SELECT id FROM expenses WHERE name = 'Hotel')`); err != nil {
		t.Fatal(err)
	}
	page := body(t, h.get("/groups/1"))
	if !strings.Contains(page, summaryMismatch) || strings.Contains(page, summaryMatches) {
		t.Error("group page does not warn that the balances and the debts disagree")
	}
	if n := strings.Count(page, mismatchMark); n != 2 {
		t.Errorf("%d marks, want the closed total and Bob", n)
	}
	cards, ok := groupCards(h, true)
	if ok || len(cards) != 1 || !cards[0].Mismatch {
		t.Fatalf("groupSummary = %+v (ok %v), want one card that does not match", cards, ok)
	}
	for _, p := range cards[0].People {
		if p.Mismatch != (p.Name == "bob@example.com") {
			t.Errorf("%s: mismatch %v", p.Name, p.Mismatch)
		}
	}
}

// TestGroupSummaryCurrencyWithoutSpending: a currency that only ever saw a
// settlement gets its own card -- the balance it left is still checked -- with
// nothing spent and no category section.
func TestGroupSummaryCurrencyWithoutSpending(t *testing.T) {
	h := summaryHarness(t)
	if _, err := h.st.CreateExpense(context.Background(), &store.Expense{
		Name: "Settlement", Category: "settlement", Amount: 500, SplitType: "SETTLEMENT",
		ExpenseDate: "2026-03-12", Currency: "EUR", PaidBy: 1, AddedBy: 1, GroupID: sql.NullInt64{Int64: 1, Valid: true},
	}, []store.ExpenseParticipant{{UserID: 1, Amount: 500}, {UserID: 2, Amount: -500}}); err != nil {
		t.Fatal(err)
	}
	cards, ok := groupCards(h, true)
	if !ok || len(cards) != 2 || cards[0].Currency != "EUR" || cards[0].Total != 0 || len(cards[0].Categories) != 0 || cards[1].Total != 20900 {
		t.Fatalf("groupSummary = %+v (ok %v), want an EUR card with nothing spent, then USD", cards, ok)
	}
	page := body(t, h.get("/groups/1"))
	if !strings.Contains(page, "0.00 EUR") || !strings.Contains(page, "209.00 USD") {
		t.Error("group page missing one of the two currency cards")
	}
	if n := strings.Count(page, "By category"); n != 1 {
		t.Errorf("%d category sections, want only the USD one", n)
	}
}

// TestGroupSummaryHiddenWhenEmpty: a group with no expenses has no section.
func TestGroupSummaryHiddenWhenEmpty(t *testing.T) {
	h := newHarness(t)
	h.register("Alice", "alice@example.com", "password123")
	h.post("/groups/create", url.Values{"name": {"Trip"}, "currency": {"USD"}})
	if page := body(t, h.get("/groups/1")); strings.Contains(page, summaryHeading) {
		t.Error("an empty group shows a summary")
	}
}

// TestPercentOf covers the refund cases a percentage cannot describe.
func TestPercentOf(t *testing.T) {
	for _, tc := range []struct {
		part, total int64
		want        string
	}{{5, 10, "50%"}, {0, 10, "0%"}, {1, 3, "33%"}, {-1, 10, ""}, {5, 0, ""}, {5, -10, ""}} {
		if got := percentOf(tc.part, tc.total); got != tc.want {
			t.Errorf("percentOf(%d, %d) = %q, want %q", tc.part, tc.total, got, tc.want)
		}
	}
}
