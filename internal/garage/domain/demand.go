package domain

import "flintsoftware.vn/flint-gara/internal/kernel"

// Wanted is a part that the owner of a vehicle agreed to, on a job that is not finished.
type Wanted struct {
	ID          string  `json:"id"`
	JobID       string  `json:"job_id"`
	ItemID      string  `json:"item_id"`
	Name        string  `json:"name"`
	Unit        string  `json:"unit"`
	Qty         float64 `json:"qty"`
	WarehouseID string  `json:"warehouse_id"`
	Number      string  `json:"number"`
	VehicleID   string  `json:"vehicle_id"`
	Need        float64 `json:"need"`  // still to be handed out
	Short       float64 `json:"short"` // of that, not on the shelf
}

// Shelf is one part in one warehouse. An empty warehouse is all of them together.
type Shelf struct{ ItemID, WarehouseID string }

// Demand is what open jobs still need from the shelves.
type Demand struct {
	Held  map[Shelf]float64
	ByJob map[string][]Wanted
	All   []Wanted
}

// Share divides the stock among the jobs. Lines come oldest job first and are served in that order: whoever comes
// after the stock runs out is short. handed tells what a job already has of a part.
func Share(lines []Wanted, stock map[Shelf]float64, handed func(jobID, itemID string) float64, p kernel.Precision) *Demand {
	d := &Demand{Held: map[Shelf]float64{}, ByJob: map[string][]Wanted{}}
	left := map[Shelf]float64{}
	for k, v := range stock {
		left[k] = v
	}
	for _, l := range lines {
		if l.Need = p.Round(l.Qty - handed(l.JobID, l.ItemID)); l.Need <= 0 {
			continue
		}
		here := Shelf{l.ItemID, l.WarehouseID}
		got := max(0, min(l.Need, left[here]))
		left[here] = p.Round(left[here] - got)
		l.Short = p.Round(l.Need - got)
		for _, k := range []Shelf{here, {l.ItemID, ""}} {
			d.Held[k] = p.Round(d.Held[k] + l.Need)
		}
		d.ByJob[l.JobID] = append(d.ByJob[l.JobID], l)
		d.All = append(d.All, l)
	}
	return d
}

// ShortOf counts the lines of a job that wait for goods to come in.
func (d *Demand) ShortOf(jobID string) (names []string) {
	names = []string{}
	for _, l := range d.ByJob[jobID] {
		if l.Short > 0 {
			names = append(names, l.Name)
		}
	}
	return names
}
