package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"flintsoftware.vn/flint-gara/internal/garage/domain"
	"flintsoftware.vn/flint-gara/internal/kernel"
)

// take writes a receipt for a job. The caller saves the job.
func (s *Service) take(ctx context.Context, w *domain.WorkOrder, in ReceiptInput) (string, error) {
	r, err := s.readReceipt(in)
	if err != nil {
		return "", err
	}
	if err := w.Take(r.Kind, r.Amount); err != nil {
		return "", err
	}
	r.JobID, r.CustomerID = &w.ID, w.CustomerID
	return r.ID, s.keep(ctx, r)
}

func (s *Service) readReceipt(in ReceiptInput) (*domain.Receipt, error) {
	r := &domain.Receipt{ID: kernel.NewID(), Kind: domain.Collect, OccurredAt: kernel.StampOr(in.OccurredAt), CreatedAt: kernel.Now()}
	if in.Kind == domain.Refund {
		r.Kind = domain.Refund
	}
	var f kernel.Fields
	r.Amount = f.Money(in.Amount, "Số tiền")
	r.Note = f.Text(in.Note, "Ghi chú", 300)
	if f.Err != nil {
		return nil, f.Err
	}
	if r.Amount == 0 {
		return nil, kernel.Invalid("Nhập số tiền.")
	}
	methods := s.Config.Get().PaymentMethods
	if r.Method = cmp.Or(in.Method, methods[0]); !slices.Contains(methods, r.Method) {
		return nil, kernel.Invalid("Hình thức thanh toán \"%s\" không còn dùng, tải lại trang rồi chọn lại.", kernel.Clip(r.Method, 60))
	}
	return r, nil
}

func (s *Service) keep(ctx context.Context, r *domain.Receipt) (err error) {
	kind := CollectNumber
	if r.Kind == domain.Refund {
		kind = RefundNumber
	}
	if r.Number, err = s.NextNumber(ctx, kind); err != nil {
		return err
	}
	return s.SaveReceipt(ctx, *r, true)
}

// TakeMoney writes a receipt: for a job, or for what a customer owed before the garage used this program.
func (s *Service) TakeMoney(ctx context.Context, in ReceiptInput) (id string, err error) {
	if in.JobID != "" {
		err = s.change(ctx, in.JobID, func(ctx context.Context, w *domain.WorkOrder) error { id, err = s.take(ctx, w, in); return err })
		return id, err
	}
	err = s.Tx(ctx, func(ctx context.Context) error {
		r, err := s.readReceipt(in)
		if err != nil {
			return err
		}
		c, err := s.account(ctx, in.CustomerID)
		if err != nil {
			return err
		}
		if c == nil {
			return kernel.Invalid("Chọn khách.")
		}
		if r.Kind == domain.Refund {
			return kernel.Invalid("Chọn phiếu sửa cần hoàn tiền.")
		}
		if r.Amount > c.OpeningLeft {
			return kernel.Invalid("Nợ đầu kỳ chỉ còn %s.", kernel.FormatVN(float64(max(0, c.OpeningLeft))))
		}
		r.CustomerID, id = c.ID, r.ID
		return s.keep(ctx, r)
	})
	return id, err
}

// CollectDebt takes money of a customer who owes for several jobs: the opening balance first, then the oldest job, with
// a receipt for each.
func (s *Service) CollectDebt(ctx context.Context, customerID string, in PayInput) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		c, err := s.account(ctx, customerID)
		if err != nil {
			return err
		}
		if c == nil {
			return kernel.NotFound("")
		}
		left, err := in.Amount.Money("Số tiền")
		if err != nil {
			return err
		}
		if left == 0 {
			return kernel.Invalid("Nhập số tiền.")
		}
		if left > c.Receivable {
			return kernel.Invalid("Khách chỉ còn nợ %s.", kernel.FormatVN(float64(max(0, c.Receivable))))
		}
		pay := func(debt int64, to ReceiptInput) error {
			amount := min(left, debt)
			if amount <= 0 {
				return nil
			}
			left -= amount
			to.Amount, to.Method, to.Note = kernel.N(float64(amount)), in.Method, in.Note
			_, err := s.TakeMoney(ctx, to)
			return err
		}
		if err := pay(c.OpeningLeft, ReceiptInput{CustomerID: customerID}); err != nil {
			return err
		}
		jobs, err := s.JobRows(ctx, JobFilter{Customer: customerID})
		if err != nil {
			return err
		}
		paid, err := s.Paid(ctx, "")
		if err != nil {
			return err
		}
		jobs = slices.DeleteFunc(jobs, func(j JobRow) bool { return j.Status != domain.Delivered })
		slices.SortStableFunc(jobs, func(a, b JobRow) int { return cmp.Compare(*a.DeliveredAt, *b.DeliveredAt) })
		for _, j := range jobs {
			if err := pay(j.Total-paid[j.ID], ReceiptInput{JobID: j.ID}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) CancelReceipt(ctx context.Context, id string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		r, err := s.Store.Receipt(ctx, id)
		if err != nil {
			return err
		}
		if r == nil {
			return kernel.NotFound("")
		}
		if r.Cancelled {
			return kernel.Invalid("Phiếu đã hủy.")
		}
		if r.JobID != nil {
			if err := s.change(ctx, *r.JobID, func(_ context.Context, w *domain.WorkOrder) error { return w.TakeBack(*r) }); err != nil {
				return err
			}
		}
		r.Cancelled = true
		return s.SaveReceipt(ctx, *r, false)
	})
}

func (s *Service) ReceiptView(ctx context.Context, id string) (*ReceiptRow, error) {
	rows, err := s.Receipts(ctx, ReceiptFilter{ID: id})
	if err == nil && len(rows) == 0 {
		err = kernel.NotFound("")
	}
	if err != nil {
		return nil, err
	}
	return &rows[0], nil
}

func (s *Service) ReceiptList(ctx context.Context, f ReceiptFilter) (*ReceiptList, error) {
	rows, err := s.Receipts(ctx, f)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(f.Query) != "" {
		rows = slices.DeleteFunc(rows, func(r ReceiptRow) bool {
			return !matches(f.Query, or(r.Plate, ""), r.Number, or(r.JobNumber, ""), r.CustomerName, r.CustomerPhone, r.Note)
		})
	}
	out := &ReceiptList{Count: len(rows)}
	for _, r := range rows {
		switch {
		case r.Cancelled:
		case r.Kind == domain.Collect:
			out.Collected += r.Amount
		default:
			out.Refunded += r.Amount
		}
	}
	out.Rows = rows[:min(len(rows), 3000, cmp.Or(max(0, f.Limit), 300))]
	return out, nil
}

// matches looks for words in texts, and for a plate written in any way.
func matches(query, plate string, words ...string) bool {
	key := domain.PlateKey(query)
	return strings.Contains(kernel.Fold(strings.Join(words, " ")), fold(query)) || key != "" && strings.Contains(domain.PlateKey(plate), key)
}
