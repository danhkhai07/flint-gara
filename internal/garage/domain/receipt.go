package domain

import "flintsoftware.vn/flint-gara/internal/kernel"

type MoneyKind string

const (
	Collect MoneyKind = "collect"
	Refund  MoneyKind = "refund"
)

var MoneyKinds = []MoneyKind{Collect, Refund}

// Receipt is money that a customer gave or got back. Without a job it pays the opening balance.
type Receipt struct {
	ID         string    `json:"id"`
	Number     string    `json:"number"`
	Kind       MoneyKind `json:"kind"`
	CustomerID string    `json:"customer_id"`
	JobID      *string   `json:"job_id"`
	Amount     int64     `json:"amount"`
	Method     string    `json:"method"`
	Note       string    `json:"note"`
	OccurredAt string    `json:"occurred_at"`
	Cancelled  bool      `json:"cancelled"`
	CreatedAt  string    `json:"created_at"`
}

// Take writes money down on a job. Until the vehicle is finished any amount is a deposit.
func (w *WorkOrder) Take(kind MoneyKind, amount int64) error {
	if w.Status == Cancelled && kind == Collect {
		return kernel.Invalid("Phiếu đã hủy.")
	}
	if left := w.Total - w.Paid; kind == Collect && w.Status != Received && w.Status != Working && amount > left {
		return kernel.Invalid("%s chỉ còn phải thu %s.", w.Number, kernel.FormatVN(float64(max(0, left))))
	}
	if kind == Refund {
		most := w.Paid
		if w.Status == Delivered {
			most -= w.Total
		}
		if amount > most {
			return kernel.Invalid("Chỉ hoàn được tối đa %s.", kernel.FormatVN(float64(max(0, most))))
		}
		amount = -amount
	}
	w.Paid += amount
	w.Rev++
	return nil
}

// TakeBack undoes a receipt.
func (w *WorkOrder) TakeBack(r Receipt) error {
	if r.Kind == Collect {
		if w.Paid < r.Amount {
			return kernel.Invalid("Phiếu thu này đã được hoàn lại cho khách.")
		}
		w.Paid -= r.Amount
	} else {
		w.Paid += r.Amount
	}
	w.Rev++
	return nil
}
