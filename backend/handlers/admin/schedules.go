package admin

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"lintas/models"
	"lintas/services"
)

func ListSchedules(r *web.Request) *web.Response {
	p := parsePage(r, 20)
	qs := r.URL.Query()
	where := "WHERE 1=1"
	args := []any{}

	if date := strings.TrimSpace(qs.Get("date")); date != "" {
		where += " AND s.departure_date = ?"
		args = append(args, date)
	}
	if status := strings.TrimSpace(qs.Get("status")); status != "" {
		where += " AND s.status = ?"
		args = append(args, status)
	}
	if routeID := strings.TrimSpace(qs.Get("route_id")); routeID != "" {
		where += " AND s.route_id = ?"
		args = append(args, routeID)
	}
	if poolID := strings.TrimSpace(qs.Get("origin_pool_id")); poolID != "" {
		where += " AND r.origin_pool_id = ?"
		args = append(args, poolID)
	}
	if search := strings.TrimSpace(qs.Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (s.schedule_code LIKE ? OR op.city LIKE ? OR dp.city LIKE ? OR COALESCE(v.plate_number, '') LIKE ? OR COALESCE(d.name, '') LIKE ?)"
		args = append(args, like, like, like, like, like)
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, `
		SELECT COUNT(*) AS total
		FROM schedules s
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		LEFT JOIN vehicles v ON v.id = s.vehicle_id
		LEFT JOIN drivers d ON d.id = s.driver_id
		`+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	queryArgs := append(append([]any{}, args...), p.PerPage, p.Offset)
	rows, err := db.Select[models.ScheduleDetail](r, `
		SELECT s.*,
			r.origin_pool_id, r.destination_pool_id, r.fleet_class_id,
			r.duration_minutes, r.distance_km, r.boarding_gate,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city,
			fc.code AS fleet_class_code, fc.name AS fleet_class_name, fc.seat_layout, fc.amenities,
			COALESCE(v.code, '') AS vehicle_code, COALESCE(v.plate_number, '') AS vehicle_plate, COALESCE(v.model, '') AS vehicle_model,
			COALESCE(d.name, '') AS driver_name, COALESCE(d.phone, '') AS driver_phone,
			COALESCE((SELECT COUNT(*) FROM booking_seats bs WHERE bs.schedule_id = s.id AND bs.status != 'cancelled'), 0) AS booked_seats,
			(s.total_seats - COALESCE((SELECT COUNT(*) FROM booking_seats bs WHERE bs.schedule_id = s.id AND bs.status != 'cancelled'), 0)) AS available_seats
		FROM schedules s
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		LEFT JOIN vehicles v ON v.id = s.vehicle_id
		LEFT JOIN drivers d ON d.id = s.driver_id
		`+where+`
		ORDER BY s.departure_date DESC, s.departure_time ASC
		LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"schedules": rows,
		"meta":      buildMeta(p, cnt.Total),
	})
}

func GetSchedule(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	sched, err := services.LoadScheduleDetail(r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.JSON(map[string]any{"message": "Jadwal tidak ditemukan."}).WithStatus(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	seats, err := db.Select[models.BookingSeatDetail](r, `
		SELECT bs.*, b.booking_code, b.payment_method, b.payment_status, b.status AS booking_status
		FROM booking_seats bs
		JOIN bookings b ON b.id = bs.booking_id
		WHERE bs.schedule_id = ? AND bs.status != 'cancelled'
		ORDER BY bs.seat_number ASC`, id)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"schedule": sched,
		"seats":    seats,
	})
}

type ScheduleForm struct {
	RouteID       int64  `json:"route_id"`
	VehicleID     *int64 `json:"vehicle_id"`
	DriverID      *int64 `json:"driver_id"`
	DepartureDate string `json:"departure_date"`
	DepartureTime string `json:"departure_time"`
	Price         int64  `json:"price"`
	Status        string `json:"status"`
	Notes         string `json:"notes"`
}

func (f *ScheduleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RouteID, rule.Required, rule.Min(1)),
		rule.Field(&f.DepartureDate, rule.Required, rule.Max(20)),
		rule.Field(&f.DepartureTime, rule.Required, rule.Max(10)),
	)
}

func CreateSchedule(r *web.Request) *web.Response {
	form, err := r.Validate[ScheduleForm]()
	if err != nil {
		return web.Fail(err)
	}
	route, err := db.SelectOne[models.RouteDetail](r, `
		SELECT r.*, fc.seat_capacity
		FROM routes r
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		WHERE r.id = ?`, form.RouteID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid("route_id", "Rute tidak ditemukan.")
		}
		return web.Fail(err)
	}

	price := form.Price
	if price <= 0 {
		price = route.BasePrice
	}
	if form.VehicleID != nil && *form.VehicleID <= 0 {
		form.VehicleID = nil
	}
	if form.DriverID != nil && *form.DriverID <= 0 {
		form.DriverID = nil
	}
	status := strings.TrimSpace(form.Status)
	if status == "" {
		status = "scheduled"
	}

	now := time.Now()
	code, err := services.GenerateScheduleCode(r, form.DepartureDate, now)
	if err != nil {
		return web.Fail(err)
	}
	arrival := services.ComputeArrivalTime(form.DepartureTime, route.DurationMinutes)

	id, err := db.Table("schedules").InsertGetID(r, db.Values{
		"schedule_code":  code,
		"route_id":       form.RouteID,
		"vehicle_id":     form.VehicleID,
		"driver_id":      form.DriverID,
		"departure_date": form.DepartureDate,
		"departure_time": form.DepartureTime,
		"arrival_time":   arrival,
		"price":          price,
		"total_seats":    route.SeatCapacity,
		"status":         status,
		"notes":          form.Notes,
		"created_at":     now,
		"updated_at":     now,
	})
	if err != nil {
		return web.Fail(err)
	}

	sched, err := services.LoadScheduleDetail(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"schedule": sched})
}

type GenerateSchedulesForm struct {
	RouteID   int64    `json:"route_id"`
	StartDate string   `json:"start_date"`
	Days      int      `json:"days"`
	Times     []string `json:"times"`
	VehicleID *int64   `json:"vehicle_id"`
	DriverID  *int64   `json:"driver_id"`
	Price     int64    `json:"price"`
}

func (f *GenerateSchedulesForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RouteID, rule.Required, rule.Min(1)),
		rule.Field(&f.StartDate, rule.Required),
		rule.Field(&f.Days, rule.Required, rule.Min(1), rule.Max(31)),
	)
}

func GenerateSchedules(r *web.Request) *web.Response {
	form, err := r.Validate[GenerateSchedulesForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Times) == 0 {
		return web.Invalid("times", "Masukkan minimal satu jam keberangkatan.")
	}
	start, err := time.Parse("2006-01-02", form.StartDate)
	if err != nil {
		return web.Invalid("start_date", "Format tanggal harus YYYY-MM-DD.")
	}
	route, err := db.SelectOne[models.RouteDetail](r, `
		SELECT r.*, fc.seat_capacity
		FROM routes r
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		WHERE r.id = ?`, form.RouteID)
	if err != nil {
		return web.Invalid("route_id", "Rute tidak ditemukan.")
	}
	price := form.Price
	if price <= 0 {
		price = route.BasePrice
	}
	if form.VehicleID != nil && *form.VehicleID <= 0 {
		form.VehicleID = nil
	}
	if form.DriverID != nil && *form.DriverID <= 0 {
		form.DriverID = nil
	}

	var validTimes int
	now := time.Now()
	var createdCount int
	for _, tm := range form.Times {
		if strings.TrimSpace(tm) != "" {
			validTimes++
		}
	}
	if validTimes == 0 {
		return web.Invalid("times", "Masukkan minimal satu jam keberangkatan yang valid.")
	}
	err = db.Transaction(r, func(txCtx context.Context) error {
		for d := 0; d < form.Days; d++ {
			depDate := start.AddDate(0, 0, d).Format("2006-01-02")
			for _, tm := range form.Times {
				tm = strings.TrimSpace(tm)
				if tm == "" {
					continue
				}
				exists, err := db.Table("schedules").
					Where("route_id", "=", form.RouteID).
					Where("departure_date", "=", depDate).
					Where("departure_time", "=", tm).
					Count(txCtx)
				if err != nil {
					return err
				}
				if exists > 0 {
					continue
				}
				code, err := services.GenerateScheduleCode(txCtx, depDate, now)
				if err != nil {
					return err
				}
				if _, err := db.Table("schedules").InsertGetID(txCtx, db.Values{
					"schedule_code":  code,
					"route_id":       form.RouteID,
					"vehicle_id":     form.VehicleID,
					"driver_id":      form.DriverID,
					"departure_date": depDate,
					"departure_time": tm,
					"arrival_time":   services.ComputeArrivalTime(tm, route.DurationMinutes),
					"price":          price,
					"total_seats":    route.SeatCapacity,
					"status":         "scheduled",
					"created_at":     now,
					"updated_at":     now,
				}); err != nil {
					return err
				}
				createdCount++
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"created_count": createdCount})
}

func UpdateSchedule(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[ScheduleForm]()
	if err != nil {
		return web.Fail(err)
	}
	existing, err := services.LoadScheduleDetail(r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	route, err := db.Table("routes").Find[models.Route](r, form.RouteID)
	if err != nil {
		return web.Invalid("route_id", "Rute tidak ditemukan.")
	}
	if route.FleetClassID != existing.FleetClassID {
		activeCnt, err := db.Table("bookings").Where("schedule_id", "=", id).Where("status", "!=", "cancelled").Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if activeCnt > 0 {
			return web.Invalid("route_id", "Tidak dapat mengganti kelas armada karena jadwal sudah memiliki pemesanan aktif.")
		}
	}
	if form.VehicleID != nil && *form.VehicleID <= 0 {
		form.VehicleID = nil
	}
	if form.DriverID != nil && *form.DriverID <= 0 {
		form.DriverID = nil
	}
	price := form.Price
	if price <= 0 {
		price = route.BasePrice
	}
	status := strings.TrimSpace(form.Status)
	if status == "" {
		status = "scheduled"
	}
	switch status {
	case "scheduled", "boarding", "departed", "arrived", "cancelled":
	default:
		return web.Invalid("status", "Status jadwal tidak valid.")
	}
	if status == "cancelled" && existing.Status != "cancelled" {
		activeCnt, err := db.Table("bookings").Where("schedule_id", "=", id).Where("status", "!=", "cancelled").Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if activeCnt > 0 {
			return web.Invalid("status", "Batalkan pemesanan penumpang terlebih dahulu sebelum membatalkan jadwal.")
		}
	}
	if _, err := db.Table("schedules").Where("id", "=", id).Update(r, db.Values{
		"route_id":       form.RouteID,
		"vehicle_id":     form.VehicleID,
		"driver_id":      form.DriverID,
		"departure_date": form.DepartureDate,
		"departure_time": form.DepartureTime,
		"arrival_time":   services.ComputeArrivalTime(form.DepartureTime, route.DurationMinutes),
		"price":          price,
		"status":         status,
		"notes":          form.Notes,
		"updated_at":     time.Now(),
	}); err != nil {
		return web.Fail(err)
	}

	sched, err := services.LoadScheduleDetail(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"schedule": sched})
}

type ScheduleStatusForm struct {
	Status string `json:"status"`
}

func (f *ScheduleStatusForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("scheduled", "boarding", "departed", "arrived", "cancelled")),
	)
}

func UpdateScheduleStatus(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[ScheduleStatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	schedCur, err := db.Table("schedules").Find[models.Schedule](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if form.Status == "cancelled" && schedCur.Status != "cancelled" {
		activeCnt, err := db.Table("bookings").Where("schedule_id", "=", id).Where("status", "!=", "cancelled").Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if activeCnt > 0 {
			return web.Invalid("status", "Tidak dapat membatalkan jadwal yang masih memiliki pemesanan aktif.")
		}
	}
	if _, err := db.Table("schedules").Where("id", "=", id).Update(r, db.Values{
		"status":     form.Status,
		"updated_at": time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	if form.Status == "arrived" {
		_, _ = db.Table("bookings").Where("schedule_id", "=", id).Where("status", "=", "boarded").Update(r, db.Values{
			"status":     "completed",
			"updated_at": time.Now(),
		})
	}
	sched, err := services.LoadScheduleDetail(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"schedule": sched})
}

func DeleteSchedule(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	cnt, err := db.Table("bookings").Where("schedule_id", "=", id).Where("status", "!=", "cancelled").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if cnt > 0 {
		return web.Invalid("schedule", "Tidak dapat menghapus jadwal yang sudah memiliki pemesanan aktif.")
	}
	if _, err := db.Table("schedules").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func ScheduleManifestPDF(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	sched, err := services.LoadScheduleDetail(r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	seats, err := db.Select[models.BookingSeatDetail](r, `
		SELECT bs.*, b.booking_code, b.payment_method, b.payment_status, b.status AS booking_status
		FROM booking_seats bs
		JOIN bookings b ON b.id = bs.booking_id
		WHERE bs.schedule_id = ? AND bs.status != 'cancelled'
		ORDER BY bs.seat_number ASC`, id)
	if err != nil {
		return web.Fail(err)
	}
	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	pdfBytes, err := services.BuildTripManifestPDF(company, *sched, seats)
	if err != nil {
		return web.Fail(err)
	}
	return pdfResponse(fmt.Sprintf("manifest-%s.pdf", sched.ScheduleCode), pdfBytes, r.URL.Query().Get("download") == "1")
}
