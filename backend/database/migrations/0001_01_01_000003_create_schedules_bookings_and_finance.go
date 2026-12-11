package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createSchedulesBookingsAndFinanceTables(ctx context.Context) error {
	if err := schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("type").Default("individual")
		table.String("contact_person").Default("")
		table.String("phone")
		table.String("email").Default("")
		table.Text("address").Default("")
		table.String("city").Default("")
		table.String("id_number").Default("")
		table.BigInteger("credit_limit").Default(0)
		table.Integer("payment_terms_days").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "schedules", func(table *schema.Blueprint) {
		table.ID()
		table.String("schedule_code").Unique()
		table.ForeignID("route_id").Constrained().References("routes").CascadeOnDelete()
		table.BigInteger("vehicle_id").Nullable()
		table.BigInteger("driver_id").Nullable()
		table.String("departure_date")
		table.String("departure_time")
		table.String("arrival_time")
		table.BigInteger("price").Default(0)
		table.Integer("total_seats").Default(8)
		table.String("status").Default("scheduled")
		table.Text("notes").Default("")
		table.Timestamps()

		table.Index("departure_date", "status")
		table.Index("route_id", "departure_date")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.String("invoice_number").Unique()
		table.ForeignID("customer_id").Constrained().References("customers")
		table.String("issue_date")
		table.String("due_date")
		table.BigInteger("subtotal").Default(0)
		table.BigInteger("tax_amount").Default(0)
		table.BigInteger("discount_amount").Default(0)
		table.BigInteger("total_amount").Default(0)
		table.BigInteger("paid_amount").Default(0)
		table.String("status").Default("unpaid")
		table.Text("notes").Default("")
		table.BigInteger("created_by").Nullable()
		table.Timestamps()

		table.Index("customer_id", "status")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "bookings", func(table *schema.Blueprint) {
		table.ID()
		table.String("booking_code").Unique()
		table.ForeignID("schedule_id").Constrained().References("schedules")
		table.BigInteger("customer_id").Nullable()
		table.BigInteger("invoice_id").Nullable()

		table.String("passenger_name")
		table.String("passenger_phone")
		table.String("passenger_email").Default("")
		table.Text("pickup_notes").Default("")
		table.Integer("passenger_count").Default(1)
		table.String("seat_numbers")

		table.BigInteger("ticket_subtotal").Default(0)
		table.BigInteger("service_fee").Default(0)
		table.BigInteger("discount_amount").Default(0)
		table.BigInteger("total_amount").Default(0)

		table.String("payment_method").Default("qris")
		table.String("payment_status").Default("unpaid")
		table.BigInteger("paid_amount").Default(0)
		table.Timestamp("paid_at").Nullable()

		table.String("status").Default("booked")
		table.Timestamp("checked_in_at").Nullable()
		table.String("checked_in_by").Default("")
		table.Text("notes").Default("")
		table.BigInteger("created_by").Nullable()
		table.Timestamps()

		table.Index("schedule_id", "status")
		table.Index("customer_id", "invoice_id")
		table.Index("created_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "booking_seats", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("booking_id").Constrained().References("bookings").CascadeOnDelete()
		table.ForeignID("schedule_id").Constrained().References("schedules").CascadeOnDelete()
		table.String("seat_number")
		table.String("passenger_name")
		table.String("passenger_phone").Default("")
		table.String("status").Default("reserved")
		table.Timestamps()

		table.Index("schedule_id", "seat_number")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_active_seat ON booking_seats(schedule_id, seat_number) WHERE status != 'cancelled'"); err != nil {
		return err
	}

	if err := schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.String("payment_number").Unique()
		table.BigInteger("booking_id").Nullable()
		table.BigInteger("invoice_id").Nullable()
		table.BigInteger("customer_id").Nullable()
		table.BigInteger("pool_id").Nullable()
		table.BigInteger("amount")
		table.String("method")
		table.String("reference_no").Default("")
		table.String("payment_date")
		table.Text("notes").Default("")
		table.BigInteger("recorded_by").Nullable()
		table.Timestamps()

		table.Index("payment_date")
		table.Index("booking_id")
		table.Index("invoice_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "expenses", func(table *schema.Blueprint) {
		table.ID()
		table.String("expense_number").Unique()
		table.BigInteger("pool_id").Nullable()
		table.BigInteger("schedule_id").Nullable()
		table.String("category")
		table.Text("description")
		table.BigInteger("amount")
		table.String("expense_date")
		table.String("payment_method").Default("cash")
		table.String("reference_no").Default("")
		table.BigInteger("recorded_by").Nullable()
		table.Timestamps()

		table.Index("expense_date", "category")
	})
}
