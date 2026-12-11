package admin

import (
	"context"
	"errors"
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

func ListBookings(r *web.Request) *web.Response {
	p := parsePage(r, 15)
	qs := r.URL.Query()
	where := "WHERE 1=1"
	args := []any{}

	if search := strings.TrimSpace(qs.Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (b.booking_code LIKE ? OR b.passenger_name LIKE ? OR b.passenger_phone LIKE ? OR b.seat_numbers LIKE ?)"
		args = append(args, like, like, like, like)
	}
	if status := strings.TrimSpace(qs.Get("status")); status != "" {
		where += " AND b.status = ?"
		args = append(args, status)
	}
	if payStatus := strings.TrimSpace(qs.Get("payment_status")); payStatus != "" {
		where += " AND b.payment_status = ?"
		args = append(args, payStatus)
	}
	if date := strings.TrimSpace(qs.Get("departure_date")); date != "" {
		where += " AND s.departure_date = ?"
		args = append(args, date)
	}
	if poolID := strings.TrimSpace(qs.Get("origin_pool_id")); poolID != "" {
		where += " AND r.origin_pool_id = ?"
		args = append(args, poolID)
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, `
		SELECT COUNT(*) AS total
		FROM bookings b
		JOIN schedules s ON s.id = b.schedule_id
		JOIN routes r ON r.id = s.route_id
		`+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	queryArgs := append(append([]any{}, args...), p.PerPage, p.Offset)
	rows, err := db.Select[models.BookingDetail](r, `
		SELECT b.*,
			s.schedule_code, s.departure_date, s.departure_time, s.arrival_time,
			r.boarding_gate, r.origin_pool_id, r.destination_pool_id,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city,
			fc.code AS fleet_class_code, fc.name AS fleet_class_name,
			COALESCE(v.code, '') AS vehicle_code, COALESCE(v.plate_number, '') AS vehicle_plate,
			COALESCE(d.name, '') AS driver_name,
			COALESCE(c.name, b.passenger_name) AS customer_name,
			COALESCE(i.invoice_number, '') AS invoice_number
		FROM bookings b
		JOIN schedules s ON s.id = b.schedule_id
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		LEFT JOIN vehicles v ON v.id = s.vehicle_id
		LEFT JOIN drivers d ON d.id = s.driver_id
		LEFT JOIN customers c ON c.id = b.customer_id
		LEFT JOIN invoices i ON i.id = b.invoice_id
		`+where+`
		ORDER BY b.created_at DESC, b.id DESC
		LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"bookings": rows,
		"meta":     buildMeta(p, cnt.Total),
	})
}

func GetBooking(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	booking, err := services.LoadBookingDetail(r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.JSON(map[string]any{"message": "Pemesanan tidak ditemukan."}).WithStatus(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	seats, err := db.Table("booking_seats").Where("booking_id", "=", id).OrderBy("seat_number").Get[models.BookingSeat](r)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := db.Table("payments").Where("booking_id", "=", id).OrderByDesc("id").Get[models.Payment](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"booking":  booking,
		"seats":    seats,
		"payments": payments,
	})
}

type AdminCreateBookingForm struct {
	ScheduleID     int64                         `json:"schedule_id"`
	CustomerID     *int64                        `json:"customer_id"`
	PassengerName  string                        `json:"passenger_name"`
	PassengerPhone string                        `json:"passenger_phone"`
	PassengerEmail string                        `json:"passenger_email"`
	PickupNotes    string                        `json:"pickup_notes"`
	Seats          []services.SeatPassengerInput `json:"seats"`
	ServiceFee     int64                         `json:"service_fee"`
	DiscountAmount int64                         `json:"discount_amount"`
	PaymentMethod  string                        `json:"payment_method"`
	PayNow         bool                          `json:"pay_now"`
	PaidAmount     int64                         `json:"paid_amount"`
	ReferenceNo    string                        `json:"reference_no"`
	Notes          string                        `json:"notes"`
}

func (f *AdminCreateBookingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ScheduleID, rule.Required, rule.Min(1)),
		rule.Field(&f.PassengerName, rule.Required, rule.Max(120)),
		rule.Field(&f.PassengerPhone, rule.Required, rule.Max(40)),
		rule.Field(&f.PaymentMethod, rule.Required, rule.In("cash", "transfer", "qris", "invoice")),
	)
}

func CreateBooking(r *web.Request) *web.Response {
	form, err := r.Validate[AdminCreateBookingForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.CustomerID != nil && *form.CustomerID <= 0 {
		form.CustomerID = nil
	}
	var userID *int64
	if cur := models.CurrentUser(r); cur != nil {
		userID = &cur.ID
	}

	booking, err := services.From(r).CreateBooking(r, services.CreateBookingInput{
		ScheduleID:     form.ScheduleID,
		CustomerID:     form.CustomerID,
		PassengerName:  form.PassengerName,
		PassengerPhone: form.PassengerPhone,
		PassengerEmail: form.PassengerEmail,
		PickupNotes:    form.PickupNotes,
		Seats:          form.Seats,
		ServiceFee:     form.ServiceFee,
		DiscountAmount: form.DiscountAmount,
		PaymentMethod:  form.PaymentMethod,
		PayNow:         form.PayNow,
		PaidAmount:     form.PaidAmount,
		ReferenceNo:    form.ReferenceNo,
		Notes:          form.Notes,
		CreatedBy:      userID,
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

	seats, _ := db.Table("booking_seats").Where("booking_id", "=", booking.ID).OrderBy("seat_number").Get[models.BookingSeat](r)
	return web.Created(map[string]any{
		"booking": booking,
		"seats":   seats,
	})
}

type BookingStatusForm struct {
	Status string `json:"status"`
}

func (f *BookingStatusForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("booked", "confirmed", "checked_in", "boarded", "completed", "cancelled", "no_show")),
	)
}

func UpdateBookingStatus(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[BookingStatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	bookingBefore, err := services.LoadBookingDetail(r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if bookingBefore.Status == "cancelled" && form.Status != "cancelled" {
		return web.Invalid("status", "Booking yang sudah dibatalkan tidak dapat diaktifkan kembali.")
	}
	if (form.Status == "checked_in" || form.Status == "boarded" || form.Status == "completed") &&
		bookingBefore.PaymentStatus != "paid" && bookingBefore.PaymentMethod != "invoice" {
		return web.Invalid("status", "Konfirmasi pelunasan pembayaran terlebih dahulu sebelum Check-In atau Boarding penumpang.")
	}

	cur := models.CurrentUser(r)
	actor := "Petugas Pool"
	if cur != nil {
		actor = cur.Name
	}
	now := time.Now()

	err = db.Transaction(r, func(txCtx context.Context) error {
		vals := db.Values{
			"status":     form.Status,
			"updated_at": now,
		}
		if form.Status == "checked_in" || form.Status == "boarded" {
			vals["checked_in_at"] = now
			vals["checked_in_by"] = actor
		}
		if _, err := db.Table("bookings").Where("id", "=", id).Update(txCtx, vals); err != nil {
			return err
		}

		seatStatus := "reserved"
		switch form.Status {
		case "checked_in":
			seatStatus = "checked_in"
		case "boarded", "completed":
			seatStatus = "boarded"
		case "cancelled", "no_show":
			seatStatus = "cancelled"
		}
		if _, err := db.Table("booking_seats").Where("booking_id", "=", id).Update(txCtx, db.Values{
			"status":     seatStatus,
			"updated_at": now,
		}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	booking, err := services.LoadBookingDetail(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"booking": booking})
}

type BookingPaymentForm struct {
	Amount      int64  `json:"amount"`
	Method      string `json:"method"`
	ReferenceNo string `json:"reference_no"`
	PaymentDate string `json:"payment_date"`
	Notes       string `json:"notes"`
}

func (f *BookingPaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
		rule.Field(&f.Method, rule.Required, rule.In("cash", "transfer", "qris")),
	)
}

func RecordBookingPayment(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[BookingPaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	booking, err := services.LoadBookingDetail(r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if booking.InvoiceID != nil {
		return web.Invalid("amount", "Pemesanan ini sudah ditagihkan pada Invoice. Catat pelunasan melalui menu Invoice.")
	}
	if booking.Status == "cancelled" {
		return web.Invalid("amount", "Booking yang sudah dibatalkan tidak dapat dibayar.")
	}
	remaining := booking.TotalAmount - booking.PaidAmount
	if remaining <= 0 {
		return web.Invalid("amount", "Tiket ini sudah lunas.")
	}
	if form.Amount > remaining {
		return web.Invalid("amount", "Nominal melebihi sisa tagihan.")
	}
	payDate := strings.TrimSpace(form.PaymentDate)
	if payDate == "" {
		payDate = time.Now().Format("2006-01-02")
	}
	var userID *int64
	if cur := models.CurrentUser(r); cur != nil {
		userID = &cur.ID
	}
	now := time.Now()

	err = db.Transaction(r, func(txCtx context.Context) error {
		payNum, err := services.GenerateDocNumber(txCtx, "payments", "payment_number", "PAY", now)
		if err != nil {
			return err
		}
		poolID := booking.OriginPoolID
		if _, err := db.Table("payments").InsertGetID(txCtx, db.Values{
			"payment_number": payNum,
			"booking_id":     booking.ID,
			"customer_id":    booking.CustomerID,
			"pool_id":        poolID,
			"amount":         form.Amount,
			"method":         form.Method,
			"reference_no":   form.ReferenceNo,
			"payment_date":   payDate,
			"notes":          form.Notes,
			"recorded_by":    userID,
			"created_at":     now,
			"updated_at":     now,
		}); err != nil {
			return err
		}

		newPaid := booking.PaidAmount + form.Amount
		payStatus := "partial"
		bookStatus := booking.Status
		if newPaid >= booking.TotalAmount {
			payStatus = "paid"
			if bookStatus == "booked" {
				bookStatus = "confirmed"
			}
		}
		_, err = db.Table("bookings").Where("id", "=", booking.ID).Update(txCtx, db.Values{
			"paid_amount":    newPaid,
			"payment_status": payStatus,
			"paid_at":        now,
			"status":         bookStatus,
			"updated_at":     now,
		})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	updated, err := services.LoadBookingDetail(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"booking": updated})
}

func BookingPDF(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	booking, err := services.LoadBookingDetail(r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	seats, err := db.Table("booking_seats").Where("booking_id", "=", id).OrderBy("seat_number").Get[models.BookingSeat](r)
	if err != nil {
		return web.Fail(err)
	}
	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	baseURL := fmt.Sprintf("http://%s", r.Host)
	if r.TLS != nil {
		baseURL = fmt.Sprintf("https://%s", r.Host)
	}
	pdfBytes, err := services.BuildBoardingPassPDF(company, *booking, seats, baseURL)
	if err != nil {
		return web.Fail(err)
	}
	return pdfResponse(fmt.Sprintf("e-ticket-%s.pdf", booking.BookingCode), pdfBytes, r.URL.Query().Get("download") == "1")
}

func DeleteBooking(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	booking, err := db.Table("bookings").Find[models.Booking](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if booking.InvoiceID != nil {
		return web.Invalid("booking", "Pemesanan yang sudah ditagihkan di invoice tidak dapat dihapus.")
	}
	if _, err := db.Table("bookings").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
