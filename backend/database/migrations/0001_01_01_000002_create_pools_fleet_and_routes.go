package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPoolsFleetAndRoutesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "company_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("company_name")
		table.String("tagline")
		table.Text("description")
		table.Text("address")
		table.String("city")
		table.String("phone")
		table.String("whatsapp")
		table.String("email")
		table.String("website")
		table.String("npwp").Default("")
		table.String("bank_name").Default("")
		table.String("bank_account_number").Default("")
		table.String("bank_account_holder").Default("")
		table.String("booking_prefix").Default("LNT")
		table.String("invoice_prefix").Default("INV")
		table.Integer("cancellation_hours").Default(6)
		table.Integer("seat_hold_minutes").Default(15)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "pools", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("city")
		table.String("province")
		table.Text("address")
		table.String("phone")
		table.Text("facilities").Default("")
		table.Boolean("is_hub").Default(false)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "fleet_classes", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.Text("description")
		table.Integer("seat_capacity").Default(8)
		table.Text("seat_layout")
		table.Text("amenities").Default("")
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "vehicles", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("plate_number").Unique()
		table.String("model")
		table.ForeignID("fleet_class_id").Constrained().References("fleet_classes")
		table.BigInteger("home_pool_id").Nullable()
		table.Integer("seat_capacity").Default(8)
		table.Integer("year").Default(2024)
		table.String("status").Default("active")
		table.Text("notes").Default("")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "drivers", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("phone")
		table.String("license_number")
		table.String("license_expiry").Default("")
		table.BigInteger("pool_id").Nullable()
		table.String("status").Default("active")
		table.Text("notes").Default("")
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "routes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("origin_pool_id").Constrained().References("pools").CascadeOnDelete()
		table.ForeignID("destination_pool_id").Constrained().References("pools").CascadeOnDelete()
		table.ForeignID("fleet_class_id").Constrained().References("fleet_classes").CascadeOnDelete()
		table.BigInteger("base_price").Default(0)
		table.Integer("duration_minutes").Default(180)
		table.Integer("distance_km").Default(150)
		table.String("boarding_gate").Default("Peron 1")
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("origin_pool_id", "destination_pool_id", "fleet_class_id")
	})
}
