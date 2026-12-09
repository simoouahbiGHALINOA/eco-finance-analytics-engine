package analyticsengine

import (
	"errors"
	"reflect"
	"testing"
)

func TestSummarizeCashFlowsGroupsAndSortsSyntheticEvents(t *testing.T) {
	result, err := SummarizeCashFlows([]CashEvent{
		{EventID: "e-2", PortfolioID: "sample-b", Date: "2026-05-04", Currency: "USD", Kind: "cash_debit", AmountMinor: 125},
		{EventID: "e-1", PortfolioID: "sample-a", Date: "2026-05-04", Currency: "USD", Kind: "cash_credit", AmountMinor: 500},
		{EventID: "e-3", PortfolioID: "sample-a", Date: "2026-05-04", Currency: "USD", Kind: "cash_debit", AmountMinor: 70},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []DailyCashFlow{
		{PortfolioID: "sample-a", Date: "2026-05-04", Currency: "USD", CreditsMinor: 500, DebitsMinor: 70, NetMinor: 430, EventCount: 2},
		{PortfolioID: "sample-b", Date: "2026-05-04", Currency: "USD", DebitsMinor: 125, NetMinor: -125, EventCount: 1},
	}
	if !reflect.DeepEqual(result, want) {
		t.Fatalf("SummarizeCashFlows() = %#v, want %#v", result, want)
	}
}

func TestSummarizeCashFlowsRejectsInvalidAndDuplicateEvents(t *testing.T) {
	valid := CashEvent{EventID: "e-1", PortfolioID: "p", Date: "2026-05-04", Currency: "USD", Kind: "cash_credit", AmountMinor: 1}
	cases := [][]CashEvent{
		{valid, valid},
		{{EventID: "e", PortfolioID: "p", Date: "2026-02-30", Currency: "USD", Kind: "cash_credit", AmountMinor: 1}},
		{{EventID: "e", PortfolioID: "p", Date: "2026-05-04", Currency: "USD", Kind: "trade", AmountMinor: 1}},
		{{EventID: "e", PortfolioID: "p", Date: "2026-05-04", Currency: "USD", Kind: "cash_debit", AmountMinor: 0}},
	}
	for _, events := range cases {
		if _, err := SummarizeCashFlows(events); !errors.Is(err, ErrInvalidCashEvent) {
			t.Fatalf("SummarizeCashFlows(%#v) error = %v, want ErrInvalidCashEvent", events, err)
		}
	}
}

func TestSummarizeCashFlowsDetectsOverflowAndAcceptsEmptyInput(t *testing.T) {
	events := []CashEvent{
		{EventID: "e-1", PortfolioID: "p", Date: "2026-05-04", Currency: "USD", Kind: "cash_credit", AmountMinor: int64(^uint64(0) >> 1)},
		{EventID: "e-2", PortfolioID: "p", Date: "2026-05-04", Currency: "USD", Kind: "cash_credit", AmountMinor: 1},
	}
	if _, err := SummarizeCashFlows(events); !errors.Is(err, ErrInvalidCashEvent) {
		t.Fatalf("overflow error = %v, want ErrInvalidCashEvent", err)
	}
	result, err := SummarizeCashFlows(nil)
	if err != nil || len(result) != 0 {
		t.Fatalf("empty summary = %#v, %v; want empty result", result, err)
	}
}
