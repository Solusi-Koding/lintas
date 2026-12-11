package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"

	"lintas/models"
)

type Services struct{}

func New(env *config.Env, app *laravel.App) Services {
	return Services{}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

type SeatLayout struct {
	Cols int        `json:"cols"`
	Rows [][]string `json:"rows"`
}

// ExtractSeatNumbers parses fleet_classes.seat_layout JSON and returns valid passenger seat codes.
func ExtractSeatNumbers(layoutJSON string) []string {
	var layout SeatLayout
	if err := json.Unmarshal([]byte(layoutJSON), &layout); err != nil {
		return nil
	}
	seats := make([]string, 0)
	for _, row := range layout.Rows {
		for _, cell := range row {
			c := strings.TrimSpace(cell)
			if c == "" || strings.EqualFold(c, "DRIVER") || strings.EqualFold(c, "AISLE") {
				continue
			}
			seats = append(seats, c)
		}
	}
	return seats
}

// ComputeDurationMinutes calculates HH:MM arrival time from departure HH:MM and duration minutes.
func ComputeArrivalTime(departureHHMM string, durationMinutes int) string {
	parts := strings.Split(strings.TrimSpace(departureHHMM), ":")
	if len(parts) != 2 {
		return departureHHMM
	}
	var h, m int
	fmt.Sscanf(parts[0], "%d", &h)
	fmt.Sscanf(parts[1], "%d", &m)
	totalMin := (h*60 + m + durationMinutes) % (24 * 60)
	return fmt.Sprintf("%02d:%02d", totalMin/60, totalMin%60)
}

func nextSequence(ctx context.Context, table, column, prefix string) (int, error) {
	type maxRow struct {
		MaxCode *string `db:"max_code"`
	}
	row, err := db.SelectOne[maxRow](ctx,
		fmt.Sprintf("SELECT MAX(%s) AS max_code FROM %s WHERE %s LIKE ?", column, table, column),
		prefix+"%",
	)
	if err != nil {
		return 0, err
	}
	if row.MaxCode == nil || *row.MaxCode == "" {
		return 1, nil
	}
	suffix := strings.TrimPrefix(*row.MaxCode, prefix)
	var n int
	if _, err := fmt.Sscanf(suffix, "%d", &n); err != nil || n < 1 {
		count, err := db.Table(table).Where(column, "like", prefix+"%").Count(ctx)
		if err != nil {
			return 0, err
		}
		return count + 1, nil
	}
	return n + 1, nil
}

func GenerateBookingCode(ctx context.Context, prefix string, now time.Time) (string, error) {
	if strings.TrimSpace(prefix) == "" {
		prefix = "LNT"
	}
	dayPrefix := fmt.Sprintf("%s-%s-", strings.ToUpper(strings.TrimSpace(prefix)), now.Format("20060102"))
	seq, err := nextSequence(ctx, "bookings", "booking_code", dayPrefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", dayPrefix, seq), nil
}

func GenerateScheduleCode(ctx context.Context, depDate string, now time.Time) (string, error) {
	datePart := strings.ReplaceAll(strings.TrimSpace(depDate), "-", "")
	if len(datePart) != 8 {
		datePart = now.Format("20060102")
	}
	prefix := fmt.Sprintf("TRP-%s-", datePart)
	seq, err := nextSequence(ctx, "schedules", "schedule_code", prefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%03d", prefix, seq), nil
}

func GenerateDocNumber(ctx context.Context, table, column, prefix string, now time.Time) (string, error) {
	monthPrefix := fmt.Sprintf("%s-%s-", strings.ToUpper(strings.TrimSpace(prefix)), now.Format("200601"))
	seq, err := nextSequence(ctx, table, column, monthPrefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", monthPrefix, seq), nil
}

type SeatPassengerInput struct {
	SeatNumber     string `json:"seat_number"`
	PassengerName  string `json:"passenger_name"`
	PassengerPhone string `json:"passenger_phone"`
}

type CreateBookingInput struct {
	ScheduleID     int64
	CustomerID     *int64
	PassengerName  string
	PassengerPhone string
	PassengerEmail string
	PickupNotes    string
	Seats          []SeatPassengerInput
	ServiceFee     int64
	DiscountAmount int64
	PaymentMethod  string
	PayNow         bool
	PaidAmount     int64
	ReferenceNo    string
	Notes          string
	CreatedBy      *int64
}

var (
	ErrScheduleUnavailable = errors.New("jadwal tidak tersedia untuk pemesanan")
	ErrInvalidSeats        = errors.New("pilihan kursi tidak valid")
	ErrSeatAlreadyTaken    = errors.New("kursi yang dipilih sudah terisi")
)

func LoadScheduleDetail(ctx context.Context, scheduleID int64) (*models.ScheduleDetail, error) {
	row, err := db.SelectOne[models.ScheduleDetail](ctx, `
		SELECT s.*,
			r.origin_pool_id, r.destination_pool_id, r.fleet_class_id,
			r.duration_minutes, r.distance_km, r.boarding_gate,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city, op.address AS origin_address,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city, dp.address AS destination_address,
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
		WHERE s.id = ?`, scheduleID)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func LoadBookingDetail(ctx context.Context, bookingID int64) (*models.BookingDetail, error) {
	row, err := db.SelectOne[models.BookingDetail](ctx, `
		SELECT b.*,
			s.schedule_code, s.departure_date, s.departure_time, s.arrival_time,
			r.boarding_gate, r.origin_pool_id, r.destination_pool_id,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city, op.address AS origin_address,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city, dp.address AS destination_address,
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
		WHERE b.id = ?`, bookingID)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (Services) CreateBooking(ctx context.Context, input CreateBookingInput) (*models.BookingDetail, error) {
	if len(input.Seats) == 0 {
		return nil, fmt.Errorf("%w: minimal pilih 1 kursi", ErrInvalidSeats)
	}

	sched, err := LoadScheduleDetail(ctx, input.ScheduleID)
	if err != nil {
		return nil, err
	}
	if sched.Status == "cancelled" || sched.Status == "departed" || sched.Status == "arrived" {
		return nil, fmt.Errorf("%w: status jadwal %s", ErrScheduleUnavailable, sched.Status)
	}

	validSeats := ExtractSeatNumbers(sched.SeatLayout)
	seen := map[string]bool{}
	seatNames := make([]string, 0, len(input.Seats))
	cleanSeats := make([]SeatPassengerInput, 0, len(input.Seats))
	for _, s := range input.Seats {
		code := strings.ToUpper(strings.TrimSpace(s.SeatNumber))
		if code == "" || !slices.Contains(validSeats, code) {
			return nil, fmt.Errorf("%w: kursi %s tidak ada pada armada ini", ErrInvalidSeats, s.SeatNumber)
		}
		if seen[code] {
			return nil, fmt.Errorf("%w: kursi %s duplikat", ErrInvalidSeats, code)
		}
		seen[code] = true
		seatNames = append(seatNames, code)
		pName := strings.TrimSpace(s.PassengerName)
		if pName == "" {
			pName = strings.TrimSpace(input.PassengerName)
		}
		pPhone := strings.TrimSpace(s.PassengerPhone)
		if pPhone == "" {
			pPhone = strings.TrimSpace(input.PassengerPhone)
		}
		cleanSeats = append(cleanSeats, SeatPassengerInput{
			SeatNumber:     code,
			PassengerName:  pName,
			PassengerPhone: pPhone,
		})
	}

	var prefix string
	if settings, err := db.Table("company_settings").First[models.CompanySetting](ctx); err == nil && settings.BookingPrefix != "" {
		prefix = settings.BookingPrefix
	} else {
		prefix = "LNT"
	}

	now := time.Now()
	var createdID int64

	err = db.Transaction(ctx, func(txCtx context.Context) error {
		taken, err := db.Table("booking_seats").
			Where("schedule_id", "=", sched.ID).
			Where("status", "!=", "cancelled").
			WhereIn("seat_number", seatNames).
			Get[models.BookingSeat](txCtx)
		if err != nil {
			return err
		}
		if len(taken) > 0 {
			return fmt.Errorf("%w: kursi %s sudah dipesan", ErrSeatAlreadyTaken, taken[0].SeatNumber)
		}

		bookingCode, err := GenerateBookingCode(txCtx, prefix, now)
		if err != nil {
			return err
		}

		subtotal := sched.Price * int64(len(cleanSeats))
		total := subtotal + input.ServiceFee - input.DiscountAmount
		if total < 0 {
			total = 0
		}

		paymentStatus := "unpaid"
		bookingStatus := "booked"
		var paidAmount int64
		var paidAt *time.Time

		if input.PayNow && input.PaymentMethod != "invoice" {
			payAmt := input.PaidAmount
			if payAmt <= 0 || payAmt > total {
				payAmt = total
			}
			paidAmount = payAmt
			if payAmt >= total {
				paymentStatus = "paid"
				bookingStatus = "confirmed"
			} else {
				paymentStatus = "partial"
			}
			paidAt = &now
		}

		bookingID, err := db.Table("bookings").InsertGetID(txCtx, db.Values{
			"booking_code":    bookingCode,
			"schedule_id":     sched.ID,
			"customer_id":     input.CustomerID,
			"passenger_name":  strings.TrimSpace(input.PassengerName),
			"passenger_phone": strings.TrimSpace(input.PassengerPhone),
			"passenger_email": strings.TrimSpace(input.PassengerEmail),
			"pickup_notes":    strings.TrimSpace(input.PickupNotes),
			"passenger_count": len(cleanSeats),
			"seat_numbers":    strings.Join(seatNames, ", "),
			"ticket_subtotal": subtotal,
			"service_fee":     input.ServiceFee,
			"discount_amount": input.DiscountAmount,
			"total_amount":    total,
			"payment_method":  input.PaymentMethod,
			"payment_status":  paymentStatus,
			"paid_amount":     paidAmount,
			"paid_at":         paidAt,
			"status":          bookingStatus,
			"notes":           strings.TrimSpace(input.Notes),
			"created_by":      input.CreatedBy,
			"created_at":      now,
			"updated_at":      now,
		})
		if err != nil {
			return err
		}

		for _, seat := range cleanSeats {
			if _, err := db.Table("booking_seats").InsertGetID(txCtx, db.Values{
				"booking_id":      bookingID,
				"schedule_id":     sched.ID,
				"seat_number":     seat.SeatNumber,
				"passenger_name":  seat.PassengerName,
				"passenger_phone": seat.PassengerPhone,
				"status":          "reserved",
				"created_at":      now,
				"updated_at":      now,
			}); err != nil {
				if db.IsUniqueViolation(err) {
					return fmt.Errorf("%w: kursi %s baru saja dipilih penumpang lain", ErrSeatAlreadyTaken, seat.SeatNumber)
				}
				return err
			}
		}

		if paidAmount > 0 {
			payNum, err := GenerateDocNumber(txCtx, "payments", "payment_number", "PAY", now)
			if err != nil {
				return err
			}
			poolID := sched.OriginPoolID
			if _, err := db.Table("payments").InsertGetID(txCtx, db.Values{
				"payment_number": payNum,
				"booking_id":     bookingID,
				"customer_id":    input.CustomerID,
				"pool_id":        poolID,
				"amount":         paidAmount,
				"method":         input.PaymentMethod,
				"reference_no":   strings.TrimSpace(input.ReferenceNo),
				"payment_date":   now.Format("2006-01-02"),
				"notes":          "Pembayaran tiket " + bookingCode,
				"recorded_by":    input.CreatedBy,
				"created_at":     now,
				"updated_at":     now,
			}); err != nil {
				return err
			}
		}

		createdID = bookingID
		return nil
	})
	if err != nil {
		return nil, err
	}

	return LoadBookingDetail(ctx, createdID)
}

type CategoryTotal struct {
	Key   string `db:"key" json:"key"`
	Label string `db:"label" json:"label"`
	Count int64  `db:"count" json:"count"`
	Total int64  `db:"total" json:"total"`
}

type CashflowPoint struct {
	Date    string `db:"date" json:"date"`
	CashIn  int64  `db:"cash_in" json:"cash_in"`
	CashOut int64  `db:"cash_out" json:"cash_out"`
	Net     int64  `db:"net" json:"net"`
}

type ReceivableItem struct {
	Type            string `json:"type"`
	ID              int64  `json:"id"`
	DocumentNumber  string `json:"document_number"`
	PartyName       string `json:"party_name"`
	IssueDate       string `json:"issue_date"`
	DueDate         string `json:"due_date"`
	TotalAmount     int64  `json:"total_amount"`
	PaidAmount      int64  `json:"paid_amount"`
	RemainingAmount int64  `json:"remaining_amount"`
	Status          string `json:"status"`
	IsOverdue       bool   `json:"is_overdue"`
}

type FinanceReport struct {
	FromDate            string           `json:"from_date"`
	ToDate              string           `json:"to_date"`
	PoolID              int64            `json:"pool_id"`
	TotalRevenue        int64            `json:"total_revenue"`
	TotalBookings       int64            `json:"total_bookings"`
	TotalPassengers     int64            `json:"total_passengers"`
	TotalTrips          int64            `json:"total_trips"`
	OccupancyPercent    float64          `json:"occupancy_percent"`
	TotalCashIn         int64            `json:"total_cash_in"`
	TotalExpenses       int64            `json:"total_expenses"`
	NetProfit           int64            `json:"net_profit"`
	ProfitMarginPercent float64          `json:"profit_margin_percent"`
	NetCashFlow         int64            `json:"net_cash_flow"`
	TotalReceivables    int64            `json:"total_receivables"`
	OverdueReceivables  int64            `json:"overdue_receivables"`
	RevenueByClass      []CategoryTotal  `json:"revenue_by_class"`
	RevenueByPool       []CategoryTotal  `json:"revenue_by_pool"`
	CashInByMethod      []CategoryTotal  `json:"cash_in_by_method"`
	ExpensesByCategory  []CategoryTotal  `json:"expenses_by_category"`
	CashflowTimeline    []CashflowPoint  `json:"cashflow_timeline"`
	Receivables         []ReceivableItem `json:"receivables"`
}

var ExpenseCategoryLabels = map[string]string{
	"fuel":                "BBM / Solar Armada",
	"toll_parking":        "Tol Trans-Jawa & Parkir",
	"driver_allowance":    "Uang Jalan & Komisi Pengemudi",
	"vehicle_maintenance": "Servis & Ban Armada",
	"pool_rent":           "Sewa Pool & Lounge",
	"salary":              "Gaji Kru & Petugas Loket",
	"utilities":           "Listrik, Air & Wi-Fi Pool",
	"amenities":           "Snack, Air Mineral & Kabin",
	"other":               "Biaya Operasional Lainnya",
}

func (Services) BuildFinanceReport(ctx context.Context, fromDate, toDate string, poolID int64) (*FinanceReport, error) {
	if fromDate == "" {
		now := time.Now()
		fromDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
	}
	if toDate == "" {
		toDate = time.Now().Format("2006-01-02")
	}

	report := &FinanceReport{
		FromDate:           fromDate,
		ToDate:             toDate,
		PoolID:             poolID,
		RevenueByClass:     []CategoryTotal{},
		RevenueByPool:      []CategoryTotal{},
		CashInByMethod:     []CategoryTotal{},
		ExpensesByCategory: []CategoryTotal{},
		CashflowTimeline:   []CashflowPoint{},
		Receivables:        []ReceivableItem{},
	}

	bookFilter := "b.status != 'cancelled' AND substr(b.created_at, 1, 10) >= ? AND substr(b.created_at, 1, 10) <= ?"
	bookArgs := []any{fromDate, toDate}
	if poolID > 0 {
		bookFilter += " AND r.origin_pool_id = ?"
		bookArgs = append(bookArgs, poolID)
	}

	type revSummary struct {
		TotalRevenue    int64 `db:"total_revenue"`
		TotalBookings   int64 `db:"total_bookings"`
		TotalPassengers int64 `db:"total_passengers"`
	}
	rev, err := db.SelectOne[revSummary](ctx,
		`SELECT COALESCE(SUM(b.total_amount), 0) AS total_revenue,
		        COUNT(*) AS total_bookings,
		        COALESCE(SUM(b.passenger_count), 0) AS total_passengers
		 FROM bookings b
		 JOIN schedules s ON s.id = b.schedule_id
		 JOIN routes r ON r.id = s.route_id
		 WHERE `+bookFilter, bookArgs...)
	if err != nil {
		return nil, err
	}
	report.TotalRevenue = rev.TotalRevenue
	report.TotalBookings = rev.TotalBookings
	report.TotalPassengers = rev.TotalPassengers

	// Trip & seat occupancy in date window
	schedFilter := "s.status != 'cancelled' AND s.departure_date >= ? AND s.departure_date <= ?"
	schedArgs := []any{fromDate, toDate}
	if poolID > 0 {
		schedFilter += " AND r.origin_pool_id = ?"
		schedArgs = append(schedArgs, poolID)
	}
	type occSummary struct {
		TotalTrips int64 `db:"total_trips"`
		TotalSeats int64 `db:"total_seats"`
		SoldSeats  int64 `db:"sold_seats"`
	}
	occ, err := db.SelectOne[occSummary](ctx,
		`SELECT COUNT(*) AS total_trips,
		        COALESCE(SUM(s.total_seats), 0) AS total_seats,
		        COALESCE(SUM((SELECT COUNT(*) FROM booking_seats bs WHERE bs.schedule_id = s.id AND bs.status != 'cancelled')), 0) AS sold_seats
		 FROM schedules s
		 JOIN routes r ON r.id = s.route_id
		 WHERE `+schedFilter, schedArgs...)
	if err != nil {
		return nil, err
	}
	report.TotalTrips = occ.TotalTrips
	if occ.TotalSeats > 0 {
		report.OccupancyPercent = math.Round((float64(occ.SoldSeats)/float64(occ.TotalSeats))*10000) / 100
	}

	revByClass, err := db.Select[CategoryTotal](ctx,
		`SELECT fc.code AS key, fc.name AS label, COUNT(*) AS count, COALESCE(SUM(b.total_amount), 0) AS total
		 FROM bookings b
		 JOIN schedules s ON s.id = b.schedule_id
		 JOIN routes r ON r.id = s.route_id
		 JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		 WHERE `+bookFilter+`
		 GROUP BY fc.id, fc.code, fc.name
		 ORDER BY total DESC`, bookArgs...)
	if err != nil {
		return nil, err
	}
	report.RevenueByClass = revByClass

	revByPool, err := db.Select[CategoryTotal](ctx,
		`SELECT p.code AS key, p.name AS label, COUNT(*) AS count, COALESCE(SUM(b.total_amount), 0) AS total
		 FROM bookings b
		 JOIN schedules s ON s.id = b.schedule_id
		 JOIN routes r ON r.id = s.route_id
		 JOIN pools p ON p.id = r.origin_pool_id
		 WHERE `+bookFilter+`
		 GROUP BY p.id, p.code, p.name
		 ORDER BY total DESC`, bookArgs...)
	if err != nil {
		return nil, err
	}
	report.RevenueByPool = revByPool

	payFilter := "p.payment_date >= ? AND p.payment_date <= ?"
	payArgs := []any{fromDate, toDate}
	if poolID > 0 {
		payFilter += " AND p.pool_id = ?"
		payArgs = append(payArgs, poolID)
	}
	payByMethod, err := db.Select[CategoryTotal](ctx,
		`SELECT p.method AS key, UPPER(p.method) AS label, COUNT(*) AS count, COALESCE(SUM(p.amount), 0) AS total
		 FROM payments p WHERE `+payFilter+`
		 GROUP BY p.method ORDER BY total DESC`, payArgs...)
	if err != nil {
		return nil, err
	}
	report.CashInByMethod = payByMethod
	for _, item := range payByMethod {
		report.TotalCashIn += item.Total
	}

	expFilter := "e.expense_date >= ? AND e.expense_date <= ?"
	expArgs := []any{fromDate, toDate}
	if poolID > 0 {
		expFilter += " AND e.pool_id = ?"
		expArgs = append(expArgs, poolID)
	}
	expByCat, err := db.Select[CategoryTotal](ctx,
		`SELECT e.category AS key, e.category AS label, COUNT(*) AS count, COALESCE(SUM(e.amount), 0) AS total
		 FROM expenses e WHERE `+expFilter+`
		 GROUP BY e.category ORDER BY total DESC`, expArgs...)
	if err != nil {
		return nil, err
	}
	for i := range expByCat {
		if label, ok := ExpenseCategoryLabels[expByCat[i].Key]; ok {
			expByCat[i].Label = label
		}
		report.TotalExpenses += expByCat[i].Total
	}
	report.ExpensesByCategory = expByCat

	report.NetProfit = report.TotalRevenue - report.TotalExpenses
	if report.TotalRevenue > 0 {
		report.ProfitMarginPercent = math.Round((float64(report.NetProfit)/float64(report.TotalRevenue))*10000) / 100
	}
	report.NetCashFlow = report.TotalCashIn - report.TotalExpenses

	type dateAgg struct {
		Date  string `db:"dt"`
		Total int64  `db:"total"`
	}
	inDates, err := db.Select[dateAgg](ctx,
		`SELECT p.payment_date AS dt, COALESCE(SUM(p.amount), 0) AS total
		 FROM payments p WHERE `+payFilter+` GROUP BY p.payment_date ORDER BY dt ASC`, payArgs...)
	if err != nil {
		return nil, err
	}
	outDates, err := db.Select[dateAgg](ctx,
		`SELECT e.expense_date AS dt, COALESCE(SUM(e.amount), 0) AS total
		 FROM expenses e WHERE `+expFilter+` GROUP BY e.expense_date ORDER BY dt ASC`, expArgs...)
	if err != nil {
		return nil, err
	}
	timelineMap := map[string]*CashflowPoint{}
	dateOrder := make([]string, 0)
	ensureDate := func(dt string) *CashflowPoint {
		if p, ok := timelineMap[dt]; ok {
			return p
		}
		p := &CashflowPoint{Date: dt}
		timelineMap[dt] = p
		dateOrder = append(dateOrder, dt)
		return p
	}
	for _, d := range inDates {
		ensureDate(d.Date).CashIn += d.Total
	}
	for _, d := range outDates {
		ensureDate(d.Date).CashOut += d.Total
	}
	slices.Sort(dateOrder)
	for _, dt := range dateOrder {
		pt := timelineMap[dt]
		pt.Net = pt.CashIn - pt.CashOut
		report.CashflowTimeline = append(report.CashflowTimeline, *pt)
	}

	today := time.Now().Format("2006-01-02")
	invRows, err := db.Select[models.InvoiceDetail](ctx,
		`SELECT i.*, c.name AS customer_name, c.phone AS customer_phone, c.city AS customer_city, 0 AS booking_count
		 FROM invoices i
		 JOIN customers c ON c.id = i.customer_id
		 WHERE i.status IN ('unpaid', 'partial', 'overdue')
		 ORDER BY i.due_date ASC`)
	if err != nil {
		return nil, err
	}
	for _, inv := range invRows {
		rem := inv.TotalAmount - inv.PaidAmount
		if rem <= 0 {
			continue
		}
		overdue := inv.DueDate != "" && inv.DueDate < today
		report.TotalReceivables += rem
		if overdue {
			report.OverdueReceivables += rem
		}
		report.Receivables = append(report.Receivables, ReceivableItem{
			Type:            "invoice",
			ID:              inv.ID,
			DocumentNumber:  inv.InvoiceNumber,
			PartyName:       inv.CustomerName,
			IssueDate:       inv.IssueDate,
			DueDate:         inv.DueDate,
			TotalAmount:     inv.TotalAmount,
			PaidAmount:      inv.PaidAmount,
			RemainingAmount: rem,
			Status:          inv.Status,
			IsOverdue:       overdue,
		})
	}

	unbilledBookSQL := `SELECT b.*, COALESCE(c.name, b.passenger_name) AS customer_name
		 FROM bookings b
		 JOIN schedules s ON s.id = b.schedule_id
		 JOIN routes r ON r.id = s.route_id
		 LEFT JOIN customers c ON c.id = b.customer_id
		 WHERE b.invoice_id IS NULL AND b.status != 'cancelled' AND b.payment_status IN ('unpaid', 'partial')`
	unbilledArgs := []any{}
	if poolID > 0 {
		unbilledBookSQL += " AND r.origin_pool_id = ?"
		unbilledArgs = append(unbilledArgs, poolID)
	}
	unbilledBookSQL += " ORDER BY b.created_at DESC LIMIT 100"
	unbilledBookings, err := db.Select[models.BookingDetail](ctx, unbilledBookSQL, unbilledArgs...)
	if err != nil {
		return nil, err
	}
	for _, b := range unbilledBookings {
		rem := b.TotalAmount - b.PaidAmount
		if rem <= 0 {
			continue
		}
		report.TotalReceivables += rem
		report.Receivables = append(report.Receivables, ReceivableItem{
			Type:            "booking",
			ID:              b.ID,
			DocumentNumber:  b.BookingCode,
			PartyName:       fmt.Sprintf("%s (%s)", b.CustomerName, strings.ToUpper(b.PaymentMethod)),
			IssueDate:       b.CreatedAt.Format("2006-01-02"),
			DueDate:         "-",
			TotalAmount:     b.TotalAmount,
			PaidAmount:      b.PaidAmount,
			RemainingAmount: rem,
			Status:          b.PaymentStatus,
			IsOverdue:       false,
		})
	}

	return report, nil
}
