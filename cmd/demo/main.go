package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-finance-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.SummarizeCashFlows([]analyticsengine.CashEvent{
		{EventID: "sample-001", PortfolioID: "sample-portfolio", Date: "2026-05-04", Currency: "USD", Kind: "cash_credit", AmountMinor: 25000},
		{EventID: "sample-002", PortfolioID: "sample-portfolio", Date: "2026-05-04", Currency: "USD", Kind: "cash_debit", AmountMinor: 1250},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Synthetic portfolio cash-flow summary (minor currency units):")
	for _, flow := range result {
		fmt.Printf("%s %s credits=%d debits=%d net=%d events=%d\n",
			flow.Date, flow.Currency, flow.CreditsMinor, flow.DebitsMinor, flow.NetMinor, flow.EventCount)
	}
}
