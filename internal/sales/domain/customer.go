// Package domain holds the rules of selling: quotes and orders, what a customer owes, and goods that come back.
package domain

type Customer struct {
	ID                string `json:"id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Contact           string `json:"contact"`
	Phone             string `json:"phone"`
	Email             string `json:"email"`
	TaxCode           string `json:"tax_code"`
	Address           string `json:"address"`
	GroupID           string `json:"group_id"`
	Note              string `json:"note"`
	OpeningReceivable int64  `json:"opening_receivable"` // what they owed before the shop started with Flint
	CreditLimit       int64  `json:"credit_limit"`       // zero is no limit
	TermDays          int    `json:"term_days"`
	Active            bool   `json:"active"`
	CreatedAt         string `json:"created_at"`
}
