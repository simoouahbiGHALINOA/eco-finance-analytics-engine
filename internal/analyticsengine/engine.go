package analyticsengine

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

var ErrInvalidCashEvent = errors.New("invalid portfolio cash event")

type CashEvent struct {
	EventID     string
	PortfolioID string
	Date        string
	Currency    string
	Kind        string
	AmountMinor int64
}

type DailyCashFlow struct {
	PortfolioID  string
	Date         string
	Currency     string
	CreditsMinor int64
	DebitsMinor  int64
	NetMinor     int64
	EventCount   int
}

type flowKey struct {
	portfolioID string
	date        string
	currency    string
}

func SummarizeCashFlows(events []CashEvent) ([]DailyCashFlow, error) {
	groups := make(map[flowKey]*DailyCashFlow)
	seen := make(map[string]struct{})
	for _, event := range events {
		parsedDate, err := time.Parse("2006-01-02", event.Date)
		if strings.TrimSpace(event.EventID) == "" ||
			strings.TrimSpace(event.PortfolioID) == "" ||
			err != nil || parsedDate.Format("2006-01-02") != event.Date ||
			!validCurrency(event.Currency) ||
			(event.Kind != "cash_credit" && event.Kind != "cash_debit") ||
			event.AmountMinor <= 0 {
			return nil, fmt.Errorf("%w: event id, portfolio, ISO date, currency, kind, and positive amount are required", ErrInvalidCashEvent)
		}
		if _, exists := seen[event.EventID]; exists {
			return nil, fmt.Errorf("%w: duplicate event id %q", ErrInvalidCashEvent, event.EventID)
		}
		seen[event.EventID] = struct{}{}
		key := flowKey{portfolioID: event.PortfolioID, date: event.Date, currency: event.Currency}
		flow := groups[key]
		if flow == nil {
			flow = &DailyCashFlow{PortfolioID: event.PortfolioID, Date: event.Date, Currency: event.Currency}
			groups[key] = flow
		}
		if event.Kind == "cash_credit" {
			if event.AmountMinor > math.MaxInt64-flow.CreditsMinor {
				return nil, fmt.Errorf("%w: credit aggregate overflow", ErrInvalidCashEvent)
			}
			flow.CreditsMinor += event.AmountMinor
		} else {
			if event.AmountMinor > math.MaxInt64-flow.DebitsMinor {
				return nil, fmt.Errorf("%w: debit aggregate overflow", ErrInvalidCashEvent)
			}
			flow.DebitsMinor += event.AmountMinor
		}
		flow.EventCount++
	}

	result := make([]DailyCashFlow, 0, len(groups))
	for _, flow := range groups {
		flow.NetMinor = flow.CreditsMinor - flow.DebitsMinor
		result = append(result, *flow)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].PortfolioID != result[j].PortfolioID {
			return result[i].PortfolioID < result[j].PortfolioID
		}
		if result[i].Date != result[j].Date {
			return result[i].Date < result[j].Date
		}
		return result[i].Currency < result[j].Currency
	})
	return result, nil
}

func validCurrency(currency string) bool {
	if len(currency) != 3 || currency != strings.ToUpper(currency) {
		return false
	}
	for _, character := range currency {
		if character < 'A' || character > 'Z' {
			return false
		}
	}
	return true
}
