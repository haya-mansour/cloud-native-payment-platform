package risk

import (
	"errors"
	"strings"
)

var ErrInvalidPayment = errors.New("invalid payment request")

type Payment struct {
	PaymentID   string
	AccountID   string
	AmountMinor int64
	Currency    string
}

type Decision string

const (
	Approved Decision = "APPROVED"
	Rejected Decision = "REJECTED"
)

type Result struct {
	Decision Decision
	Reason   string
}

type Engine struct {
	maxAmountMinor int64
}

func NewEngine(maxAmountMinor int64) *Engine {
	return &Engine{maxAmountMinor: maxAmountMinor}
}

func (e *Engine) Assess(payment Payment) (Result, error) {
	if strings.TrimSpace(payment.PaymentID) == "" ||
		strings.TrimSpace(payment.AccountID) == "" ||
		payment.AmountMinor <= 0 {
		return Result{}, ErrInvalidPayment
	}

	if payment.Currency != "EUR" {
		return Result{
			Decision: Rejected,
			Reason:   "Demo supports EUR only",
		}, nil
	}

	if payment.AmountMinor > e.maxAmountMinor {
		return Result{
			Decision: Rejected,
			Reason:   "Payment exceeds demo risk threshold",
		}, nil
	}

	return Result{
		Decision: Approved,
		Reason:   "Risk assessment passed",
	}, nil
}
