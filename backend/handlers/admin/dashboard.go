package admin

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"lintas/models"
	"lintas/services"
)

func Dashboard(r *web.Request) *web.Response {
	now := time.Now()
	today := now.Format("2006-01-02")
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")

	finance, err := services.From(r).BuildFinanceReport(r, monthStart, today, 0)
	if err != nil {
		return web.Fail(err)
	}

	todayBookings, err := db.Table("bookings").
		Where("status", "!=", "cancelled").
		WhereRaw("substr(created_at, 1, 10) = ?", today).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	type paxAgg struct {
		Total int64 `db:"total"`
	}
	todayPax, err := db.SelectOne[paxAgg](r,
		`SELECT COALESCE(SUM(b.passenger_count), 0) AS total
		 FROM bookings b
		 JOIN schedules s ON s.id = b.schedule_id
		 WHERE b.status != 'cancelled' AND s.departure_date = ?`, today)
	if err != nil {
		return web.Fail(err)
	}

	activeTripsToday, err := db.Table("schedules").
		Where("departure_date", "=", today).
		WhereIn("status", []string{"scheduled", "boarding", "departed"}).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	todaySchedules, err := db.Select[models.ScheduleDetail](r, `
		SELECT s.*,
			r.origin_pool_id, r.destination_pool_id, r.fleet_class_id,
			r.duration_minutes, r.distance_km, r.boarding_gate,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city,
			fc.code AS fleet_class_code, fc.name AS fleet_class_name, fc.seat_layout, fc.amenities,
			COALESCE(v.code, '') AS vehicle_code, COALESCE(v.plate_number, '') AS vehicle_plate,
			COALESCE(d.name, '') AS driver_name,
			COALESCE((SELECT COUNT(*) FROM booking_seats bs WHERE bs.schedule_id = s.id AND bs.status != 'cancelled'), 0) AS booked_seats,
			(s.total_seats - COALESCE((SELECT COUNT(*) FROM booking_seats bs WHERE bs.schedule_id = s.id AND bs.status != 'cancelled'), 0)) AS available_seats
		FROM schedules s
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		LEFT JOIN vehicles v ON v.id = s.vehicle_id
		LEFT JOIN drivers d ON d.id = s.driver_id
		WHERE s.departure_date = ?
		ORDER BY s.departure_time ASC LIMIT 8`, today)
	if err != nil {
		return web.Fail(err)
	}

	recentBookings, err := db.Select[models.BookingDetail](r, `
		SELECT b.*,
			s.schedule_code, s.departure_date, s.departure_time,
			op.code AS origin_pool_code, op.city AS origin_city,
			dp.code AS destination_pool_code, dp.city AS destination_city,
			fc.code AS fleet_class_code, fc.name AS fleet_class_name
		FROM bookings b
		JOIN schedules s ON s.id = b.schedule_id
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		ORDER BY b.created_at DESC LIMIT 8`)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"kpi": map[string]any{
			"today_bookings":      todayBookings,
			"today_passengers":    todayPax.Total,
			"active_trips_today":  activeTripsToday,
			"occupancy_percent":   finance.OccupancyPercent,
			"month_revenue":       finance.TotalRevenue,
			"month_cash_in":       finance.TotalCashIn,
			"month_expenses":      finance.TotalExpenses,
			"month_net_profit":    finance.NetProfit,
			"profit_margin":       finance.ProfitMarginPercent,
			"total_receivables":   finance.TotalReceivables,
			"overdue_receivables": finance.OverdueReceivables,
		},
		"today_schedules":   todaySchedules,
		"recent_bookings":   recentBookings,
		"cashflow_timeline": finance.CashflowTimeline,
		"revenue_by_class":  finance.RevenueByClass,
	})
}
