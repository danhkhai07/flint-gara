package app

import (
	"context"
	"maps"
	"sync"

	"flintsoftware.vn/flint-gara/internal/kernel"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/sales/domain"
)

// Books is what every order has come to and what every customer owes, at one moment. It never changes once it has
// been handed out.
type Books struct {
	cursor   int64
	day      string
	raw      map[string]*domain.Standing    // as delivered, before the money is spread
	of       map[string]map[string]struct{} // the orders of each customer
	Orders   map[string]*domain.Standing    // settled
	Accounts map[string]domain.Account      // by customer
}

func (b *Books) copy() *Books {
	return &Books{b.cursor, b.day, maps.Clone(b.raw), maps.Clone(b.of), maps.Clone(b.Orders), maps.Clone(b.Accounts)}
}
func (b *Books) place(o *domain.Standing) {
	own := maps.Clone(b.of[o.CustomerID])
	if own == nil {
		own = map[string]struct{}{}
	}
	own[o.ID] = struct{}{}
	b.raw[o.ID], b.of[o.CustomerID] = o, own
}
func (b *Books) remove(o *domain.Standing) {
	own := maps.Clone(b.of[o.CustomerID])
	delete(own, o.ID)
	b.of[o.CustomerID] = own
	delete(b.raw, o.ID)
	delete(b.Orders, o.ID)
}

// Of returns the orders of one customer.
func (b *Books) Of(customerID string) []*domain.Standing {
	out := make([]*domain.Standing, 0, len(b.of[customerID]))
	for id := range b.of[customerID] {
		out = append(out, b.Orders[id])
	}
	return out
}

// Bookkeeper keeps the books in memory and works out again only what has changed. The database writes down every
// change, whichever domain or program made it, so nothing has to remember to tell the bookkeeper.
type Bookkeeper struct {
	Ledger Ledger
	Held   func(ctx context.Context, customerIDs []string) (map[string]int64, error)
	Config *config.Live
	mu     sync.Mutex
	kept   *Books
}

const tooMany = 400 // from here on starting again is faster

func (k *Bookkeeper) Now(ctx context.Context) (*Books, error) {
	memo, day := k.Ledger.Memo(ctx), k.Config.Get().Clock().Today()
	current, _ := memo[k].(*Books)
	if current == nil {
		k.mu.Lock()
		current = k.kept
		k.mu.Unlock()
	}
	last, err := k.Ledger.LastChange(ctx)
	if err != nil {
		return nil, err
	}
	if current != nil && current.day == day && current.cursor == last {
		memo[k] = current
		return current, nil
	}
	var next *Books
	if current != nil && current.day == day && current.cursor < last && last-current.cursor <= tooMany {
		if next, err = k.catchUp(ctx, current); err != nil {
			return nil, err
		}
	}
	if next == nil { // also when others have seen more than this request can see
		if next, err = k.start(ctx, day, last); err != nil {
			return nil, err
		}
	}
	memo[k] = next
	if !k.Ledger.Writing(ctx) {
		k.keep(next)
		return next, nil
	}
	k.Ledger.AfterCommit(ctx, func() { k.keep(next) })
	if last%50 == 0 {
		err = k.Ledger.ForgetChanges(ctx, last-5000)
	}
	return next, err
}

func (k *Bookkeeper) keep(b *Books) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.kept == nil || k.kept.cursor < b.cursor || k.kept.day != b.day {
		k.kept = b
	}
}

// Forget is for the demo, whose whole database is replaced.
func (k *Bookkeeper) Forget() { k.mu.Lock(); k.kept = nil; k.mu.Unlock() }

func (k *Bookkeeper) standings(ctx context.Context, orderIDs []string) ([]*domain.Standing, error) {
	facts, err := k.Ledger.Facts(ctx, orderIDs)
	if err != nil {
		return nil, err
	}
	cfg, out := k.Config.Get(), make([]*domain.Standing, len(facts))
	for i, f := range facts {
		out[i] = domain.NewStanding(f, cfg.QuantityDecimals, cfg.Clock())
	}
	return out, nil
}

func (k *Bookkeeper) start(ctx context.Context, day string, last int64) (*Books, error) {
	b := &Books{last, day, map[string]*domain.Standing{}, map[string]map[string]struct{}{}, map[string]*domain.Standing{}, map[string]domain.Account{}}
	all, err := k.standings(ctx, nil)
	if err != nil {
		return nil, err
	}
	for _, o := range all { // the same as place, without copying
		if b.of[o.CustomerID] == nil {
			b.of[o.CustomerID] = map[string]struct{}{}
		}
		b.raw[o.ID], b.of[o.CustomerID][o.ID] = o, struct{}{}
	}
	return b, k.settle(ctx, b, nil)
}

// settle spreads the money of these customers, or of everyone, over their orders.
func (k *Bookkeeper) settle(ctx context.Context, b *Books, customers []string) error {
	openings, err := k.Ledger.Openings(ctx, customers)
	if err != nil {
		return err
	}
	money, err := k.Ledger.Money(ctx, customers)
	if err != nil {
		return err
	}
	held, err := k.Held(ctx, customers)
	if err != nil {
		return err
	}
	for _, id := range customers {
		if _, ok := openings[id]; !ok {
			delete(b.Accounts, id)
		}
	}
	for id, opening := range openings {
		raw := make([]*domain.Standing, 0, len(b.of[id]))
		for order := range b.of[id] {
			raw = append(raw, b.raw[order])
		}
		orders, account := domain.Settle(opening, raw, money[id], held, b.day)
		for _, o := range orders {
			b.Orders[o.ID] = o
		}
		b.Accounts[id] = account
	}
	return nil
}

// catchUp returns nil when the list of changes has a hole, because the oldest ones were cleared away.
func (k *Bookkeeper) catchUp(ctx context.Context, old *Books) (*Books, error) {
	changes, err := k.Ledger.Changes(ctx, old.cursor)
	if err != nil || len(changes) == 0 || changes[0].ID != old.cursor+1 {
		return nil, err
	}
	b := old.copy()
	b.cursor = changes[len(changes)-1].ID
	orders, customers := map[string]struct{}{}, map[string]struct{}{}
	for _, c := range changes {
		if c.OrderID != nil {
			orders[*c.OrderID] = struct{}{}
		}
		if c.CustomerID != nil {
			customers[*c.CustomerID] = struct{}{}
		}
	}
	if len(orders) > 0 {
		for id := range orders {
			if o := b.raw[id]; o != nil {
				b.remove(o)
				customers[o.CustomerID] = struct{}{}
			}
		}
		fresh, err := k.standings(ctx, keys(orders))
		if err != nil {
			return nil, err
		}
		for _, o := range fresh {
			b.place(o)
			customers[o.CustomerID] = struct{}{}
		}
	}
	return b, k.settle(ctx, b, keys(customers))
}

func keys(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	return out
}

// Reserved is goods that confirmed orders promise but that have not left yet, by item and warehouse.
// An empty warehouse is the sum of all.
type Reserved map[[2]string]float64

func (b *Books) Reserved(p kernel.Precision) Reserved {
	out := Reserved{}
	for _, o := range b.raw {
		for item, left := range o.Left {
			for _, key := range [][2]string{{item, o.WarehouseID}, {item, ""}} {
				out[key] = p.Round(out[key] + left)
			}
		}
	}
	return out
}
