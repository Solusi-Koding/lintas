package public

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"lintas/commands"
	"lintas/models"
	"lintas/services"
)

type DemoSample struct {
	Code   string `json:"code"`
	Status string `json:"status"`
}

func Profile(r *web.Request) *web.Response {
	settings, err := db.Table("company_settings").First[models.CompanySetting](r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	pools, err := db.Table("pools").Where("is_active", "=", true).OrderByDesc("is_hub").OrderBy("city").Get[models.Pool](r)
	if err != nil {
		return web.Fail(err)
	}

	fleetClasses, err := db.Table("fleet_classes").Where("is_active", "=", true).OrderBy("seat_capacity").Get[models.FleetClass](r)
	if err != nil {
		return web.Fail(err)
	}

	routes, err := db.Select[models.RouteDetail](r, `
		SELECT r.*,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city,
			fc.code AS fleet_class_code, fc.name AS fleet_class_name, fc.seat_capacity
		FROM routes r
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		WHERE r.is_active = 1 AND op.is_active = 1 AND dp.is_active = 1 AND fc.is_active = 1
		ORDER BY r.base_price ASC, op.city ASC`)
	if err != nil {
		return web.Fail(err)
	}

	today := time.Now().Format("2006-01-02")
	todaySchedules, err := db.Select[models.ScheduleDetail](r, `
		SELECT s.*,
			r.origin_pool_id, r.destination_pool_id, r.fleet_class_id,
			r.duration_minutes, r.distance_km, r.boarding_gate,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city,
			fc.code AS fleet_class_code, fc.name AS fleet_class_name, fc.seat_layout, fc.amenities,
			COALESCE((SELECT COUNT(*) FROM booking_seats bs WHERE bs.schedule_id = s.id AND bs.status != 'cancelled'), 0) AS booked_seats,
			(s.total_seats - COALESCE((SELECT COUNT(*) FROM booking_seats bs WHERE bs.schedule_id = s.id AND bs.status != 'cancelled'), 0)) AS available_seats
		FROM schedules s
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		WHERE s.departure_date >= ? AND s.status IN ('scheduled', 'boarding')
		ORDER BY s.departure_date ASC, s.departure_time ASC
		LIMIT 8`, today)
	if err != nil {
		return web.Fail(err)
	}

	demo := commands.IsDemoEnabled()
	var sampleCodes []DemoSample
	if demo {
		sampleCodes, _ = db.Select[DemoSample](r, `SELECT booking_code AS code, status FROM bookings ORDER BY id ASC LIMIT 3`)
	}

	return web.JSON(map[string]any{
		"company":         settings,
		"pools":           pools,
		"fleet_classes":   fleetClasses,
		"routes":          routes,
		"today_schedules": todaySchedules,
		"demo":            demo,
		"sample_codes":    sampleCodes,
	})
}

func SearchSchedules(r *web.Request) *web.Response {
	qs := r.URL.Query()
	date := strings.TrimSpace(qs.Get("date"))
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	originID, _ := strconv.ParseInt(qs.Get("origin_pool_id"), 10, 64)
	destID, _ := strconv.ParseInt(qs.Get("destination_pool_id"), 10, 64)
	classID, _ := strconv.ParseInt(qs.Get("fleet_class_id"), 10, 64)
	minSeats, _ := strconv.Atoi(qs.Get("passengers"))
	if minSeats < 1 {
		minSeats = 1
	}

	where := "WHERE s.departure_date = ? AND s.status IN ('scheduled', 'boarding')"
	args := []any{date}
	if originID > 0 {
		where += " AND r.origin_pool_id = ?"
		args = append(args, originID)
	}
	if destID > 0 {
		where += " AND r.destination_pool_id = ?"
		args = append(args, destID)
	}
	if classID > 0 {
		where += " AND r.fleet_class_id = ?"
		args = append(args, classID)
	}

	rows, err := db.Select[models.ScheduleDetail](r, `
		SELECT s.*,
			r.origin_pool_id, r.destination_pool_id, r.fleet_class_id,
			r.duration_minutes, r.distance_km, r.boarding_gate,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city, op.address AS origin_address,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city, dp.address AS destination_address,
			fc.code AS fleet_class_code, fc.name AS fleet_class_name, fc.seat_layout, fc.amenities,
			COALESCE(v.code, '') AS vehicle_code, COALESCE(v.plate_number, '') AS vehicle_plate, COALESCE(v.model, '') AS vehicle_model,
			COALESCE((SELECT COUNT(*) FROM booking_seats bs WHERE bs.schedule_id = s.id AND bs.status != 'cancelled'), 0) AS booked_seats,
			(s.total_seats - COALESCE((SELECT COUNT(*) FROM booking_seats bs WHERE bs.schedule_id = s.id AND bs.status != 'cancelled'), 0)) AS available_seats
		FROM schedules s
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		LEFT JOIN vehicles v ON v.id = s.vehicle_id
		`+where+`
		ORDER BY s.departure_time ASC`, args...)
	if err != nil {
		return web.Fail(err)
	}

	filtered := make([]models.ScheduleDetail, 0, len(rows))
	for _, s := range rows {
		if s.AvailableSeats >= int64(minSeats) {
			filtered = append(filtered, s)
		}
	}

	return web.JSON(map[string]any{
		"schedules": filtered,
		"date":      date,
	})
}

func ScheduleSeats(r *web.Request) *web.Response {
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

	seats, err := db.Table("booking_seats").
		Where("schedule_id", "=", id).
		Where("status", "!=", "cancelled").
		Get[models.BookingSeat](r)
	if err != nil {
		return web.Fail(err)
	}

	occupied := make([]string, 0, len(seats))
	for _, s := range seats {
		occupied = append(occupied, s.SeatNumber)
	}

	return web.JSON(map[string]any{
		"schedule":       sched,
		"occupied_seats": occupied,
	})
}

type PublicBookingForm struct {
	ScheduleID     int64                         `json:"schedule_id"`
	PassengerName  string                        `json:"passenger_name"`
	PassengerPhone string                        `json:"passenger_phone"`
	PassengerEmail string                        `json:"passenger_email"`
	PickupNotes    string                        `json:"pickup_notes"`
	PaymentMethod  string                        `json:"payment_method"`
	PayNow         bool                          `json:"pay_now"`
	Seats          []services.SeatPassengerInput `json:"seats"`
}

func (f *PublicBookingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ScheduleID, rule.Required, rule.Min(1)),
		rule.Field(&f.PassengerName, rule.Required, rule.Max(120)),
		rule.Field(&f.PassengerPhone, rule.Required, rule.Max(40)),
		rule.Field(&f.PaymentMethod, rule.Required, rule.In("qris", "transfer", "cash")),
	)
}

func CreateBooking(r *web.Request) *web.Response {
	form, err := r.Validate[PublicBookingForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Seats) == 0 {
		return web.Invalid("seats", "Pilih minimal 1 kursi sebelum memesan.")
	}

	// Public bookings ALWAYS start as unpaid / awaiting admin verification.
	// Only authenticated admin/cashier staff may record payments as settled.
	booking, err := services.From(r).CreateBooking(r, services.CreateBookingInput{
		ScheduleID:     form.ScheduleID,
		PassengerName:  form.PassengerName,
		PassengerPhone: form.PassengerPhone,
		PassengerEmail: form.PassengerEmail,
		PickupNotes:    form.PickupNotes,
		Seats:          form.Seats,
		PaymentMethod:  form.PaymentMethod,
		PayNow:         false,
	})
	if err != nil {
		switch {
		case errors.Is(err, services.ErrSeatAlreadyTaken):
			return web.Invalid("seats", err.Error())
		case errors.Is(err, services.ErrInvalidSeats), errors.Is(err, services.ErrScheduleUnavailable):
			return web.Invalid("schedule_id", err.Error())
		case db.IsNotFound(err):
			return web.Invalid("schedule_id", "Jadwal tidak ditemukan.")
		default:
			return web.Fail(err)
		}
	}

	seats, err := db.Table("booking_seats").Where("booking_id", "=", booking.ID).OrderBy("seat_number").Get[models.BookingSeat](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"booking": booking,
		"seats":   seats,
	})
}

type PublicConfirmPaymentForm struct {
	PaymentMethod string `json:"payment_method"`
	SenderName    string `json:"sender_name"`
	ReferenceNo   string `json:"reference_no"`
	Notes         string `json:"notes"`
}

func (f *PublicConfirmPaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaymentMethod, rule.Required, rule.In("qris", "transfer")),
		rule.Field(&f.SenderName, rule.Required, rule.Min(2), rule.Max(120)),
		rule.Field(&f.ReferenceNo, rule.Required, rule.Min(2), rule.Max(100)),
	)
}

// ConfirmPayment records passenger payment proof/reference and marks the booking
// as pending_verification so pool/finance admins can verify and confirm settlement.
func ConfirmPayment(r *web.Request) *web.Response {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	if code == "" {
		return web.Invalid("code", "Kode booking wajib diisi.")
	}
	form, err := r.Validate[PublicConfirmPaymentForm]()
	if err != nil {
		return web.Fail(err)
	}

	booking, err := db.SelectOne[models.Booking](r, "SELECT * FROM bookings WHERE UPPER(booking_code) = ? LIMIT 1", code)
	if err != nil {
		if db.IsNotFound(err) {
			return web.JSON(map[string]any{"message": "Kode booking tidak ditemukan."}).WithStatus(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if booking.Status == "cancelled" {
		return web.Invalid("booking", "Booking sudah dibatalkan.")
	}
	if booking.PaymentStatus == "paid" {
		return web.Invalid("payment_status", "Pembayaran tiket ini sudah dikonfirmasi lunas.")
	}

	now := time.Now()
	proofLine := fmt.Sprintf("[KONFIRMASI %s %s] A.n. %s • Ref: %s",
		strings.ToUpper(form.PaymentMethod),
		now.Format("02/01 15:04"),
		strings.TrimSpace(form.SenderName),
		strings.TrimSpace(form.ReferenceNo),
	)
	if extra := strings.TrimSpace(form.Notes); extra != "" {
		proofLine += " • " + extra
	}
	mergedNotes := strings.TrimSpace(booking.Notes)
	if mergedNotes != "" {
		mergedNotes = mergedNotes + "\n" + proofLine
	} else {
		mergedNotes = proofLine
	}

	if _, err := db.Table("bookings").Where("id", "=", booking.ID).Update(r, db.Values{
		"payment_method": form.PaymentMethod,
		"payment_status": "pending_verification",
		"notes":          mergedNotes,
		"updated_at":     now,
	}); err != nil {
		return web.Fail(err)
	}

	detail, err := services.LoadBookingDetail(r, booking.ID)
	if err != nil {
		return web.Fail(err)
	}
	seats, err := db.Table("booking_seats").Where("booking_id", "=", booking.ID).OrderBy("seat_number").Get[models.BookingSeat](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"booking": detail,
		"seats":   seats,
	})
}

func LookupTicket(r *web.Request) *web.Response {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	if code == "" {
		return web.Invalid("code", "Kode booking wajib diisi.")
	}

	row, err := db.SelectOne[models.BookingDetail](r, `
		SELECT b.*,
			s.schedule_code, s.departure_date, s.departure_time, s.arrival_time,
			r.boarding_gate, r.origin_pool_id, r.destination_pool_id,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city, op.address AS origin_address,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city, dp.address AS destination_address,
			fc.code AS fleet_class_code, fc.name AS fleet_class_name,
			COALESCE(v.code, '') AS vehicle_code, COALESCE(v.plate_number, '') AS vehicle_plate,
			COALESCE(d.name, '') AS driver_name
		FROM bookings b
		JOIN schedules s ON s.id = b.schedule_id
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		LEFT JOIN vehicles v ON v.id = s.vehicle_id
		LEFT JOIN drivers d ON d.id = s.driver_id
		WHERE UPPER(b.booking_code) = ?`, code)
	if err != nil {
		if db.IsNotFound(err) {
			return web.JSON(map[string]any{"message": "Kode booking tidak ditemukan."}).WithStatus(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	seats, err := db.Table("booking_seats").
		Where("booking_id", "=", row.ID).
		OrderBy("seat_number").
		Get[models.BookingSeat](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"booking": row,
		"seats":   seats,
	})
}

func TicketPDF(r *web.Request) *web.Response {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	if code == "" {
		return web.Abort(http.StatusBadRequest)
	}

	row, err := db.SelectOne[models.BookingDetail](r, `
		SELECT b.*,
			s.schedule_code, s.departure_date, s.departure_time, s.arrival_time,
			r.boarding_gate, r.origin_pool_id, r.destination_pool_id,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city, op.address AS origin_address,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city, dp.address AS destination_address,
			fc.code AS fleet_class_code, fc.name AS fleet_class_name,
			COALESCE(v.code, '') AS vehicle_code, COALESCE(v.plate_number, '') AS vehicle_plate,
			COALESCE(d.name, '') AS driver_name
		FROM bookings b
		JOIN schedules s ON s.id = b.schedule_id
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		LEFT JOIN vehicles v ON v.id = s.vehicle_id
		LEFT JOIN drivers d ON d.id = s.driver_id
		WHERE UPPER(b.booking_code) = ?`, code)
	if err != nil {
		if db.IsNotFound(err) {
			return web.JSON(map[string]any{"message": "Kode booking tidak ditemukan."}).WithStatus(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	seats, err := db.Table("booking_seats").Where("booking_id", "=", row.ID).OrderBy("seat_number").Get[models.BookingSeat](r)
	if err != nil {
		return web.Fail(err)
	}

	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	baseURL := fmt.Sprintf("http://%s", r.Host)
	if r.TLS != nil {
		baseURL = fmt.Sprintf("https://%s", r.Host)
	}
	pdfBytes, err := services.BuildBoardingPassPDF(company, row, seats, baseURL)
	if err != nil {
		return web.Fail(err)
	}

	return web.Stream(func(w io.Writer) error {
		_, writeErr := bytes.NewReader(pdfBytes).WriteTo(w)
		return writeErr
	}).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Content-Disposition", fmt.Sprintf(`inline; filename="e-ticket-%s.pdf"`, row.BookingCode)).
		WithHeader("Cache-Control", "no-store")
}
