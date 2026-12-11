package tests

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"lintas/bootstrap"
	"lintas/models"
	"lintas/services"
)

func testClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, bootstrap.Options(),
		laraveltest.Env(map[string]string{
			"APP_KEY":        "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"DATABASE_URL":   "sqlite::memory:",
			"SESSION_DRIVER": "memory",
			"CACHE_STORE":    "memory",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.SeedOnce("database"),
	)
}

func TestSeatLayoutAndArrivalTimeHelpers(t *testing.T) {
	seats := services.ExtractSeatNumbers(`{"cols":3,"rows":[["DRIVER","","1A"],["2A","","2B"],["3A","","3B"],["4A","4B","4C"]]}`)
	if len(seats) != 8 {
		t.Fatalf("expected 8 passenger seats, got %d (%v)", len(seats), seats)
	}
	if seats[0] != "1A" || seats[7] != "4C" {
		t.Fatalf("unexpected seat order: %v", seats)
	}

	arr := services.ComputeArrivalTime("08:30", 165)
	if arr != "11:15" {
		t.Fatalf("expected 11:15, got %s", arr)
	}
}

func TestPublicScheduleSearchBookingSeatLockAndETicketPDF(t *testing.T) {
	client := testClient(t)

	// Embedded SPA routes
	client.Get("/").AssertOK()
	client.Get("/pesan").AssertOK()
	client.Get("/cek-tiket").AssertOK()

	// Unmatched API path returns 404
	client.GetJSON("/api/does-not-exist").AssertStatus(http.StatusNotFound)

	// Public profile & schedules
	client.GetJSON("/api/public/profile").AssertOK()

	today := time.Now().Format("2006-01-02")
	schedRes := client.GetJSON("/api/public/schedules?date=" + today)
	schedRes.AssertOK()
	var schedBody struct {
		Schedules []models.ScheduleDetail `json:"schedules"`
	}
	if err := json.Unmarshal([]byte(schedRes.Body), &schedBody); err != nil {
		t.Fatal(err)
	}
	if len(schedBody.Schedules) == 0 {
		t.Fatal("expected seeded schedules for today")
	}

	target := schedBody.Schedules[0]
	for _, s := range schedBody.Schedules {
		if s.AvailableSeats >= 2 && s.Status == "scheduled" {
			target = s
			break
		}
	}

	// Inspect seat map
	seatRes := client.GetJSON("/api/public/schedules/" + strconvInt(target.ID) + "/seats")
	seatRes.AssertOK()

	// Create public booking on seat 3B: must ALWAYS start as unpaid/booked (awaiting payment & admin confirmation)
	bookRes := client.PostJSON("/api/public/bookings", map[string]any{
		"schedule_id":     target.ID,
		"passenger_name":  "Budi Santoso",
		"passenger_phone": "081299988877",
		"passenger_email": "budi@example.com",
		"payment_method":  "qris",
		"pay_now":         true,
		"seats": []map[string]any{
			{"seat_number": "3B", "passenger_name": "Budi Santoso", "passenger_phone": "081299988877"},
		},
	})
	bookRes.AssertStatus(http.StatusCreated)
	var booked struct {
		Booking models.BookingDetail `json:"booking"`
	}
	if err := json.Unmarshal([]byte(bookRes.Body), &booked); err != nil {
		t.Fatal(err)
	}
	if booked.Booking.BookingCode == "" || booked.Booking.PaymentStatus != "unpaid" || booked.Booking.Status != "booked" {
		t.Fatalf("expected public booking to start unpaid/booked, got: %+v", booked.Booking)
	}

	// Double-booking the same seat 3B on the same schedule must fail with 422
	dupRes := client.PostJSON("/api/public/bookings", map[string]any{
		"schedule_id":     target.ID,
		"passenger_name":  "Penumpang Kedua",
		"passenger_phone": "081300001111",
		"payment_method":  "cash",
		"pay_now":         false,
		"seats": []map[string]any{
			{"seat_number": "3B", "passenger_name": "Penumpang Kedua"},
		},
	})
	dupRes.AssertStatus(http.StatusUnprocessableEntity)

	// Public submits payment proof / reference -> transitions to pending_verification (still NOT paid)
	proofRes := client.PostJSON("/api/public/bookings/"+booked.Booking.BookingCode+"/confirm-payment", map[string]any{
		"payment_method": "qris",
		"sender_name":    "Budi Santoso",
		"reference_no":   "QRIS-REF-8891",
	})
	proofRes.AssertOK()
	var proved struct {
		Booking models.BookingDetail `json:"booking"`
	}
	if err := json.Unmarshal([]byte(proofRes.Body), &proved); err != nil {
		t.Fatal(err)
	}
	if proved.Booking.PaymentStatus != "pending_verification" {
		t.Fatalf("expected pending_verification after proof submit, got %q", proved.Booking.PaymentStatus)
	}

	// Admin cannot check-in an unverified/unpaid booking; admin must record payment first
	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "admin@lintas.id",
		"password": "password",
	}).AssertOK()
	client.PostJSON("/api/admin/bookings/"+strconvInt(booked.Booking.ID)+"/status", map[string]any{
		"status": "checked_in",
	}).AssertStatus(http.StatusUnprocessableEntity)

	// Admin confirms/records payment -> paid + confirmed, then check-in succeeds
	payRes := client.PostJSON("/api/admin/bookings/"+strconvInt(booked.Booking.ID)+"/payments", map[string]any{
		"amount":       booked.Booking.TotalAmount,
		"method":       "qris",
		"reference_no": "QRIS-REF-8891",
	})
	payRes.AssertOK()
	client.PostJSON("/api/admin/bookings/"+strconvInt(booked.Booking.ID)+"/status", map[string]any{
		"status": "checked_in",
	}).AssertOK()

	// Public ticket lookup & PDF boarding pass
	client.GetJSON("/api/public/bookings/" + booked.Booking.BookingCode).AssertOK()
	pdfRes := client.Get("/api/public/bookings/" + booked.Booking.BookingCode + "/pdf")
	pdfRes.AssertOK()
	if !strings.HasPrefix(pdfRes.Body, "%PDF-") {
		t.Fatalf("expected PDF header for public e-ticket, got %q", pdfRes.Body[:min(16, len(pdfRes.Body))])
	}
}

func TestAdminScheduleBookingCancelInvoiceFinanceAndRBAC(t *testing.T) {
	client := testClient(t)

	// Unauthenticated request returns 401
	client.GetJSON("/api/admin/dashboard").AssertStatus(http.StatusUnauthorized)

	// Login as admin
	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "admin@lintas.id",
		"password": "password",
	}).AssertOK()
	client.GetJSON("/api/admin/dashboard").AssertOK()

	rt, err := db.Table("routes").First[models.Route](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	veh, _ := db.Table("vehicles").First[models.Vehicle](client.Context())
	drv, _ := db.Table("drivers").First[models.Driver](client.Context())
	corp, _ := db.Table("customers").Where("code", "=", "PAS-001").First[models.Customer](client.Context())

	// Generate schedules batch
	depDate := time.Now().AddDate(0, 0, 3).Format("2006-01-02")
	client.PostJSON("/api/admin/schedules/generate", map[string]any{
		"route_id":   rt.ID,
		"start_date": depDate,
		"days":       2,
		"times":      []string{"08:00", "14:00"},
		"vehicle_id": veh.ID,
		"driver_id":  drv.ID,
	}).AssertStatus(http.StatusCreated)

	sched, err := db.Table("schedules").Where("departure_date", "=", depDate).First[models.Schedule](client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Create corporate invoice booking via admin counter
	bkRes := client.PostJSON("/api/admin/bookings", map[string]any{
		"schedule_id":     sched.ID,
		"customer_id":     corp.ID,
		"passenger_name":  "Nadia Corporate",
		"passenger_phone": "0811223344",
		"payment_method":  "invoice",
		"pay_now":         false,
		"seats": []map[string]any{
			{"seat_number": "1A", "passenger_name": "Nadia Corporate"},
			{"seat_number": "2A", "passenger_name": "Rudi Staff"},
		},
	})
	bkRes.AssertStatus(http.StatusCreated)
	var bkOut struct {
		Booking models.BookingDetail `json:"booking"`
	}
	if err := json.Unmarshal([]byte(bkRes.Body), &bkOut); err != nil {
		t.Fatal(err)
	}

	// Check-in passenger
	client.PostJSON("/api/admin/bookings/"+strconvInt(bkOut.Booking.ID)+"/status", map[string]any{
		"status": "checked_in",
	}).AssertOK()

	// Create corporate invoice for the booking
	invRes := client.PostJSON("/api/admin/invoices", map[string]any{
		"customer_id": corp.ID,
		"booking_ids": []int64{bkOut.Booking.ID},
		"issue_date":  time.Now().Format("2006-01-02"),
		"due_date":    time.Now().AddDate(0, 0, 14).Format("2006-01-02"),
	})
	invRes.AssertStatus(http.StatusCreated)
	var invOut struct {
		Invoice models.Invoice `json:"invoice"`
	}
	if err := json.Unmarshal([]byte(invRes.Body), &invOut); err != nil {
		t.Fatal(err)
	}

	// Pay invoice -> cascades paid to linked booking
	client.PostJSON("/api/admin/invoices/"+strconvInt(invOut.Invoice.ID)+"/payments", map[string]any{
		"amount":       invOut.Invoice.TotalAmount,
		"method":       "transfer",
		"reference_no": "TRF-CORP-99",
		"payment_date": time.Now().Format("2006-01-02"),
	}).AssertOK()

	updatedBk, err := db.Table("bookings").Find[models.Booking](client.Context(), bkOut.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedBk.PaymentStatus != "paid" {
		t.Fatalf("expected booking payment_status=paid after invoice settlement, got %s", updatedBk.PaymentStatus)
	}

	// Cancel another booking and verify seat is released for re-booking
	bk2Res := client.PostJSON("/api/admin/bookings", map[string]any{
		"schedule_id":     sched.ID,
		"passenger_name":  "Penumpang Batal",
		"passenger_phone": "081200009999",
		"payment_method":  "cash",
		"pay_now":         false,
		"seats":           []map[string]any{{"seat_number": "2B"}},
	})
	bk2Res.AssertStatus(http.StatusCreated)
	var bk2Out struct {
		Booking models.BookingDetail `json:"booking"`
	}
	_ = json.Unmarshal([]byte(bk2Res.Body), &bk2Out)

	client.PostJSON("/api/admin/bookings/"+strconvInt(bk2Out.Booking.ID)+"/status", map[string]any{
		"status": "cancelled",
	}).AssertOK()

	// Seat 2B should now be bookable again!
	client.PostJSON("/api/admin/bookings", map[string]any{
		"schedule_id":     sched.ID,
		"passenger_name":  "Penumpang Pengganti",
		"passenger_phone": "081200008888",
		"payment_method":  "cash",
		"pay_now":         true,
		"seats":           []map[string]any{{"seat_number": "2B"}},
	}).AssertStatus(http.StatusCreated)

	// Cancelling schedule with active booking must fail with 422
	client.PostJSON("/api/admin/schedules/"+strconvInt(sched.ID)+"/status", map[string]any{
		"status": "cancelled",
	}).AssertStatus(http.StatusUnprocessableEntity)

	// Cannot create an invoice for already-paid booking
	client.PostJSON("/api/admin/invoices", map[string]any{
		"customer_id": corp.ID,
		"booking_ids": []int64{bkOut.Booking.ID},
	}).AssertStatus(http.StatusUnprocessableEntity)

	// Deleting vehicle assigned to active schedule must fail with 422
	if veh.ID > 0 {
		client.Delete("/api/admin/vehicles/" + strconvInt(veh.ID)).AssertStatus(http.StatusUnprocessableEntity)
	}

	// Operational expense & finance report + PDFs + CSV
	client.PostJSON("/api/admin/expenses", map[string]any{
		"category":       "fuel",
		"description":    "Solar Test Hiace",
		"amount":         200000,
		"expense_date":   time.Now().Format("2006-01-02"),
		"payment_method": "cash",
	}).AssertStatus(http.StatusCreated)

	client.GetJSON("/api/admin/finance/report").AssertOK()
	client.Get("/api/admin/finance/export").AssertOK()

	for _, pdfPath := range []string{
		"/api/admin/schedules/" + strconvInt(sched.ID) + "/manifest-pdf",
		"/api/admin/bookings/" + strconvInt(bkOut.Booking.ID) + "/pdf",
		"/api/admin/invoices/" + strconvInt(invOut.Invoice.ID) + "/pdf",
		"/api/admin/finance/pdf",
	} {
		r := client.Get(pdfPath)
		r.AssertOK()
		if !strings.HasPrefix(r.Body, "%PDF-") {
			t.Fatalf("expected PDF header for %s", pdfPath)
		}
	}

	// RBAC check for operator role
	ops := client.NewBrowser()
	ops.PostJSON("/api/auth/login", map[string]any{
		"email":    "ops.bdg@lintas.id",
		"password": "password",
	}).AssertOK()
	ops.GetJSON("/api/admin/schedules").AssertOK()
	ops.GetJSON("/api/admin/bookings").AssertOK()
	ops.GetJSON("/api/admin/users").AssertStatus(http.StatusForbidden)
	ops.GetJSON("/api/admin/finance/report").AssertStatus(http.StatusForbidden)
}

func strconvInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
