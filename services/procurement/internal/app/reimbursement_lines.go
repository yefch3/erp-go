package app

import (
	"regexp"
	"strings"
	"time"

	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/shopspring/decimal"
)

type ReimbursementLine struct {
	Key, Date, EndDate, Origin, Destination, Item, Reason string
	Toll, Fuel, Other, Quantity, Price, Remark, Subtotal  string
}

var lineKeyPattern = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
var lineMoneyPattern = regexp.MustCompile("^[0-9]{1,16}([.][0-9]{1,2})?$")
var lineQuantityPattern = regexp.MustCompile("^[0-9]{1,16}$")

// Derive the compatibility fields used by existing approvals and payments.
// Ignore any client-provided subtotal or total.
func calculateLines(in *TravelReimbursementInput) error {
	invalid := apierr.Invalid("PR_EXPENSE_LINE_INVALID", "请检查费用明细的日期、项目、数量和金额")
	if len(in.Lines) > 500 {
		return invalid
	}
	seen := map[string]bool{}
	total := decimal.Zero
	in.TripStart, in.TripEnd, in.ExpenseDate = "", "", ""
	for i := range in.Lines {
		l := &in.Lines[i]
		if seen[l.Key] || !lineKeyPattern.MatchString(l.Key) {
			return invalid
		}
		seen[l.Key] = true
		if _, err := time.Parse("2006-01-02", l.Date); err != nil {
			return invalid
		}
		if in.ExpenseDate == "" || l.Date < in.ExpenseDate {
			in.ExpenseDate = l.Date
		}
		if in.ExpenseType == "TRAVEL" {
			l.Item, l.Quantity, l.Price = "", "", ""
			l.Origin, l.Destination = strings.TrimSpace(l.Origin), strings.TrimSpace(l.Destination)
			if l.Origin == "" || l.Destination == "" {
				return invalid
			}
			if l.EndDate == "" {
				l.EndDate = l.Date
			}
			if _, err := time.Parse("2006-01-02", l.EndDate); err != nil || l.EndDate < l.Date {
				return invalid
			}
			if in.TripStart == "" || l.Date < in.TripStart {
				in.TripStart, in.Origin = l.Date, l.Origin
			}
			if l.EndDate >= in.TripEnd {
				in.TripEnd, in.Destination = l.EndDate, l.Destination
			}
		} else {
			l.Origin, l.Destination, l.EndDate, l.Toll, l.Fuel = "", "", "", "", ""
			if strings.TrimSpace(l.Item) == "" {
				return invalid
			}
			if in.ExpenseType == "OFFICE_SUPPLIES" {
				l.Other = ""
			} else {
				l.Quantity, l.Price = "", ""
			}
		}
		sub := decimal.Zero
		if in.ExpenseType == "OFFICE_SUPPLIES" {
			if !lineQuantityPattern.MatchString(l.Quantity) || !lineMoneyPattern.MatchString(l.Price) {
				return invalid
			}
			sub = decimal.RequireFromString(l.Quantity).Mul(decimal.RequireFromString(l.Price))
		} else {
			for _, s := range []string{l.Toll, l.Fuel, l.Other} {
				if s == "" {
					continue
				}
				if !lineMoneyPattern.MatchString(s) {
					return invalid
				}
				sub = sub.Add(decimal.RequireFromString(s))
			}
		}
		if !sub.IsPositive() {
			return invalid
		}
		l.Subtotal = sub.StringFixed(2)
		total = total.Add(sub)
	}
	in.Amount = total.StringFixed(2)
	return nil
}
