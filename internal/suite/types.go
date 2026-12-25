package suite

import (
	"slices"

	"flintsoftware.vn/flint-gara/internal/access"
	"flintsoftware.vn/flint-gara/internal/delivery"
	"flintsoftware.vn/flint-gara/internal/garage"
	"flintsoftware.vn/flint-gara/internal/importing"
	"flintsoftware.vn/flint-gara/internal/inventory"
	"flintsoftware.vn/flint-gara/internal/platform/config"
	"flintsoftware.vn/flint-gara/internal/platform/router"
	"flintsoftware.vn/flint-gara/internal/purchasing"
	"flintsoftware.vn/flint-gara/internal/sales"
	"flintsoftware.vn/flint-gara/internal/shifts"
)

// Types are the structs of the API that the web app gets as TypeScript, Unions the texts with a fixed set of values.
var Types = slices.Concat([]any{config.App{}, router.IDReply{}, router.DoneReply{}, router.ErrorReply{}},
	inventory.Types, purchasing.Types, sales.Types, delivery.Types, shifts.Types, importing.Types, access.Types, garage.Types)
var Unions = slices.Concat([]any{config.AuthModes}, inventory.Unions, sales.Unions, delivery.Unions, garage.Unions)
