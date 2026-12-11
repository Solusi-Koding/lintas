package admin

import (
	"bytes"
	"context"
	"encoding/csv"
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

	"lintas/models"
	"lintas/services"
)

func ListInvoices(r *web.Request) *web.Response {
	p := parsePage(r, 15)
	qs := r.URL.Query()
	where := "WHERE 1=1"
	args := []any{}
	if status := strings.TrimSpace(qs.Get("status")); status != "" {
		where += " AND i.status = ?"
		args = append(args, status)
	}
	if search := strings.TrimSpace(qs.Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (i.invoice_number LIKE ? OR c.name LIKE ?)"
		args = append(args, like, like)
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, "SELECT COUNT(*) AS total FROM invoices i JOIN customers c ON c.id = i.customer_id "+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	queryArgs := append(append([]any{}, args...), p.PerPage, p.Offset)
	rows, err := db.Select[models.InvoiceDetail](r, `
		SELECT i.*, c.name AS customer_name, c.phone AS customer_phone, c.city AS customer_city,
			(SELECT COUNT(*) FROM bookings b WHERE b.invoice_id = i.id) AS booking_count
		FROM invoices i
		JOIN customers c ON c.id = i.customer_id
		`+where+`
		ORDER BY i.id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"invoices": rows,
		"meta":     buildMeta(p, cnt.Total),
	})
}

func GetInvoice(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	inv, err := db.SelectOne[models.InvoiceDetail](r, `
		SELECT i.*, c.name AS customer_name, c.phone AS customer_phone, c.city AS customer_city,
			(SELECT COUNT(*) FROM bookings b WHERE b.invoice_id = i.id) AS booking_count
		FROM invoices i
		JOIN customers c ON c.id = i.customer_id
		WHERE i.id = ?`, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	customer, _ := db.Table("customers").Find[models.Customer](r, inv.CustomerID)
	bookings, err := db.Select[models.BookingDetail](r, `
		SELECT b.*, s.schedule_code, s.departure_date, s.departure_time,
			op.code AS origin_pool_code, dp.code AS destination_pool_code, fc.code AS fleet_class_code
		FROM bookings b
		JOIN schedules s ON s.id = b.schedule_id
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		WHERE b.invoice_id = ?
		ORDER BY b.id ASC`, id)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := db.Table("payments").Where("invoice_id", "=", id).OrderByDesc("id").Get[models.Payment](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"invoice":  inv,
		"customer": customer,
		"bookings": bookings,
		"payments": payments,
	})
}

type CreateInvoiceForm struct {
	CustomerID     int64   `json:"customer_id"`
	BookingIDs     []int64 `json:"booking_ids"`
	IssueDate      string  `json:"issue_date"`
	DueDate        string  `json:"due_date"`
	TaxAmount      int64   `json:"tax_amount"`
	DiscountAmount int64   `json:"discount_amount"`
	Notes          string  `json:"notes"`
}

func (f *CreateInvoiceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerID, rule.Required, rule.Min(1)),
	)
}

func CreateInvoice(r *web.Request) *web.Response {
	form, err := r.Validate[CreateInvoiceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.BookingIDs) == 0 {
		return web.Invalid("booking_ids", "Pilih minimal 1 pemesanan untuk ditagihkan.")
	}
	customer, err := db.Table("customers").Find[models.Customer](r, form.CustomerID)
	if err != nil {
		return web.Invalid("customer_id", "Pelanggan korporat tidak ditemukan.")
	}

	now := time.Now()
	issueDate := strings.TrimSpace(form.IssueDate)
	if issueDate == "" {
		issueDate = now.Format("2006-01-02")
	}
	dueDate := strings.TrimSpace(form.DueDate)
	if dueDate == "" {
		terms := customer.PaymentTermsDays
		if terms <= 0 {
			terms = 14
		}
		dueDate = now.AddDate(0, 0, terms).Format("2006-01-02")
	}

	prefix := "INV"
	if s, err := db.Table("company_settings").First[models.CompanySetting](r); err == nil && s.InvoicePrefix != "" {
		prefix = s.InvoicePrefix
	}
	var userID *int64
	if cur := models.CurrentUser(r); cur != nil {
		userID = &cur.ID
	}

	var invID int64
	err = db.Transaction(r, func(txCtx context.Context) error {
		bookings, err := db.Table("bookings").WhereIn("id", form.BookingIDs).Get[models.Booking](txCtx)
		if err != nil {
			return err
		}
		if len(bookings) != len(form.BookingIDs) {
			return fmt.Errorf("sebagian booking tidak ditemukan")
		}
		var subtotal int64
		for _, b := range bookings {
			if b.CustomerID == nil || *b.CustomerID != form.CustomerID {
				return fmt.Errorf("semua booking harus milik pelanggan yang dipilih")
			}
			if b.InvoiceID != nil {
				return fmt.Errorf("booking %s sudah masuk invoice lain", b.BookingCode)
			}
			if b.Status == "cancelled" {
				return fmt.Errorf("booking %s berstatus dibatalkan", b.BookingCode)
			}
			if b.PaymentStatus == "paid" {
				return fmt.Errorf("booking %s sudah lunas", b.BookingCode)
			}
			subtotal += b.TotalAmount
		}
		total := subtotal + form.TaxAmount - form.DiscountAmount
		if total < 0 {
			total = 0
		}
		invNum, err := services.GenerateDocNumber(txCtx, "invoices", "invoice_number", prefix, now)
		if err != nil {
			return err
		}
		invID, err = db.Table("invoices").InsertGetID(txCtx, db.Values{
			"invoice_number":  invNum,
			"customer_id":     form.CustomerID,
			"issue_date":      issueDate,
			"due_date":        dueDate,
			"subtotal":        subtotal,
			"tax_amount":      form.TaxAmount,
			"discount_amount": form.DiscountAmount,
			"total_amount":    total,
			"paid_amount":     0,
			"status":          "unpaid",
			"notes":           form.Notes,
			"created_by":      userID,
			"created_at":      now,
			"updated_at":      now,
		})
		if err != nil {
			return err
		}
		_, err = db.Table("bookings").WhereIn("id", form.BookingIDs).Update(txCtx, db.Values{
			"invoice_id": invID,
			"updated_at": now,
		})
		return err
	})
	if err != nil {
		return web.Invalid("booking_ids", err.Error())
	}

	inv, err := db.Table("invoices").Find[models.Invoice](r, invID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"invoice": inv})
}

type InvoicePaymentForm struct {
	Amount      int64  `json:"amount"`
	Method      string `json:"method"`
	ReferenceNo string `json:"reference_no"`
	PaymentDate string `json:"payment_date"`
	Notes       string `json:"notes"`
}

func (f *InvoicePaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
		rule.Field(&f.Method, rule.Required, rule.In("cash", "transfer", "qris")),
	)
}

func RecordInvoicePayment(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[InvoicePaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	inv, err := db.Table("invoices").Find[models.Invoice](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if inv.Status == "void" {
		return web.Invalid("amount", "Invoice yang sudah di-void tidak dapat dibayar.")
	}
	rem := inv.TotalAmount - inv.PaidAmount
	if rem <= 0 {
		return web.Invalid("amount", "Invoice sudah lunas.")
	}
	if form.Amount > rem {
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
		if _, err := db.Table("payments").InsertGetID(txCtx, db.Values{
			"payment_number": payNum,
			"invoice_id":     inv.ID,
			"customer_id":    inv.CustomerID,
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
		newPaid := inv.PaidAmount + form.Amount
		status := "partial"
		if newPaid >= inv.TotalAmount {
			status = "paid"
		}
		if _, err := db.Table("invoices").Where("id", "=", inv.ID).Update(txCtx, db.Values{
			"paid_amount": newPaid,
			"status":      status,
			"updated_at":  now,
		}); err != nil {
			return err
		}
		if status == "paid" {
			if _, err := db.Exec(txCtx, `
				UPDATE bookings
				SET payment_status = 'paid',
					paid_amount = total_amount,
					paid_at = ?,
					status = CASE WHEN status = 'booked' THEN 'confirmed' ELSE status END,
					updated_at = ?
				WHERE invoice_id = ?`, now, now, inv.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	updated, err := db.Table("invoices").Find[models.Invoice](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"invoice": updated})
}

func VoidInvoice(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	inv, err := db.Table("invoices").Find[models.Invoice](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if inv.Status == "void" {
		return web.Invalid("invoice", "Invoice sudah di-void.")
	}
	if inv.PaidAmount > 0 {
		return web.Invalid("invoice", "Invoice yang sudah menerima pembayaran tidak dapat di-void.")
	}
	now := time.Now()
	err = db.Transaction(r, func(txCtx context.Context) error {
		if _, err := db.Table("invoices").Where("id", "=", id).Update(txCtx, db.Values{
			"status":     "void",
			"updated_at": now,
		}); err != nil {
			return err
		}
		_, err := db.Table("bookings").Where("invoice_id", "=", id).Update(txCtx, db.Values{
			"invoice_id": nil,
			"updated_at": now,
		})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	updated, _ := db.Table("invoices").Find[models.Invoice](r, id)
	return web.JSON(map[string]any{"invoice": updated})
}

func InvoicePDF(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	inv, err := db.SelectOne[models.InvoiceDetail](r, `
		SELECT i.*, c.name AS customer_name, c.phone AS customer_phone, c.city AS customer_city, 0 AS booking_count
		FROM invoices i JOIN customers c ON c.id = i.customer_id WHERE i.id = ?`, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	customer, _ := db.Table("customers").Find[models.Customer](r, inv.CustomerID)
	bookings, err := db.Select[models.BookingDetail](r, `
		SELECT b.*, s.schedule_code, s.departure_date, s.departure_time,
			op.code AS origin_pool_code, dp.code AS destination_pool_code, fc.code AS fleet_class_code
		FROM bookings b
		JOIN schedules s ON s.id = b.schedule_id
		JOIN routes r ON r.id = s.route_id
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		WHERE b.invoice_id = ?
		ORDER BY b.id ASC`, id)
	if err != nil {
		return web.Fail(err)
	}
	payments, _ := db.Table("payments").Where("invoice_id", "=", id).Get[models.Payment](r)
	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	pdfBytes, err := services.BuildInvoicePDF(company, inv, customer, bookings, payments)
	if err != nil {
		return web.Fail(err)
	}
	return pdfResponse(fmt.Sprintf("%s.pdf", inv.InvoiceNumber), pdfBytes, r.URL.Query().Get("download") == "1")
}

// --- Expenses & Payments ---

func ListExpenses(r *web.Request) *web.Response {
	p := parsePage(r, 20)
	qs := r.URL.Query()
	where := "WHERE 1=1"
	args := []any{}
	if cat := strings.TrimSpace(qs.Get("category")); cat != "" {
		where += " AND e.category = ?"
		args = append(args, cat)
	}
	if from := strings.TrimSpace(qs.Get("from")); from != "" {
		where += " AND e.expense_date >= ?"
		args = append(args, from)
	}
	if to := strings.TrimSpace(qs.Get("to")); to != "" {
		where += " AND e.expense_date <= ?"
		args = append(args, to)
	}
	if search := strings.TrimSpace(qs.Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (e.description LIKE ? OR e.expense_number LIKE ?)"
		args = append(args, like, like)
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, "SELECT COUNT(*) AS total FROM expenses e "+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	queryArgs := append(append([]any{}, args...), p.PerPage, p.Offset)
	rows, err := db.Select[models.ExpenseDetail](r, `
		SELECT e.*, COALESCE(p.name, 'Kantor Pusat') AS pool_name, COALESCE(s.schedule_code, '') AS schedule_code
		FROM expenses e
		LEFT JOIN pools p ON p.id = e.pool_id
		LEFT JOIN schedules s ON s.id = e.schedule_id
		`+where+`
		ORDER BY e.expense_date DESC, e.id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"expenses":   rows,
		"meta":       buildMeta(p, cnt.Total),
		"categories": services.ExpenseCategoryLabels,
	})
}

type ExpenseForm struct {
	PoolID        *int64 `json:"pool_id"`
	ScheduleID    *int64 `json:"schedule_id"`
	Category      string `json:"category"`
	Description   string `json:"description"`
	Amount        int64  `json:"amount"`
	ExpenseDate   string `json:"expense_date"`
	PaymentMethod string `json:"payment_method"`
	ReferenceNo   string `json:"reference_no"`
}

func (f *ExpenseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Required),
		rule.Field(&f.Description, rule.Required, rule.Max(255)),
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
		rule.Field(&f.ExpenseDate, rule.Required),
		rule.Field(&f.PaymentMethod, rule.Required, rule.In("cash", "transfer", "qris")),
	)
}

func CreateExpense(r *web.Request) *web.Response {
	form, err := r.Validate[ExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.PoolID != nil && *form.PoolID <= 0 {
		form.PoolID = nil
	}
	if form.ScheduleID != nil && *form.ScheduleID <= 0 {
		form.ScheduleID = nil
	}
	var userID *int64
	if cur := models.CurrentUser(r); cur != nil {
		userID = &cur.ID
	}
	now := time.Now()
	expNum, err := services.GenerateDocNumber(r, "expenses", "expense_number", "EXP", now)
	if err != nil {
		return web.Fail(err)
	}
	id, err := db.Table("expenses").InsertGetID(r, db.Values{
		"expense_number": expNum,
		"pool_id":        form.PoolID,
		"schedule_id":    form.ScheduleID,
		"category":       form.Category,
		"description":    form.Description,
		"amount":         form.Amount,
		"expense_date":   form.ExpenseDate,
		"payment_method": form.PaymentMethod,
		"reference_no":   form.ReferenceNo,
		"recorded_by":    userID,
		"created_at":     now,
		"updated_at":     now,
	})
	if err != nil {
		return web.Fail(err)
	}
	exp, err := db.Table("expenses").Find[models.Expense](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"expense": exp})
}

func UpdateExpense(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[ExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.PoolID != nil && *form.PoolID <= 0 {
		form.PoolID = nil
	}
	if form.ScheduleID != nil && *form.ScheduleID <= 0 {
		form.ScheduleID = nil
	}
	if _, err := db.Table("expenses").Where("id", "=", id).Update(r, db.Values{
		"pool_id":        form.PoolID,
		"schedule_id":    form.ScheduleID,
		"category":       form.Category,
		"description":    form.Description,
		"amount":         form.Amount,
		"expense_date":   form.ExpenseDate,
		"payment_method": form.PaymentMethod,
		"reference_no":   form.ReferenceNo,
		"updated_at":     time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	exp, err := db.Table("expenses").Find[models.Expense](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"expense": exp})
}

func DeleteExpense(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if _, err := db.Table("expenses").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func ListPayments(r *web.Request) *web.Response {
	p := parsePage(r, 20)
	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, "SELECT COUNT(*) AS total FROM payments")
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[models.PaymentDetail](r, `
		SELECT p.*,
			COALESCE(b.booking_code, '') AS booking_code,
			COALESCE(i.invoice_number, '') AS invoice_number,
			COALESCE(c.name, b.passenger_name, '-') AS customer_name
		FROM payments p
		LEFT JOIN bookings b ON b.id = p.booking_id
		LEFT JOIN invoices i ON i.id = p.invoice_id
		LEFT JOIN customers c ON c.id = p.customer_id
		ORDER BY p.payment_date DESC, p.id DESC LIMIT ? OFFSET ?`, p.PerPage, p.Offset)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"payments": rows,
		"meta":     buildMeta(p, cnt.Total),
	})
}

func GetFinanceReport(r *web.Request) *web.Response {
	qs := r.URL.Query()
	poolID, _ := strconv.ParseInt(qs.Get("pool_id"), 10, 64)
	rep, err := services.From(r).BuildFinanceReport(r, qs.Get("from"), qs.Get("to"), poolID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"report": rep})
}

func FinanceReportPDF(r *web.Request) *web.Response {
	qs := r.URL.Query()
	poolID, _ := strconv.ParseInt(qs.Get("pool_id"), 10, 64)
	rep, err := services.From(r).BuildFinanceReport(r, qs.Get("from"), qs.Get("to"), poolID)
	if err != nil {
		return web.Fail(err)
	}
	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	pdfBytes, err := services.BuildFinanceReportPDF(company, rep)
	if err != nil {
		return web.Fail(err)
	}
	return pdfResponse(fmt.Sprintf("laporan-keuangan-%s-%s.pdf", rep.FromDate, rep.ToDate), pdfBytes, r.URL.Query().Get("download") == "1")
}

func ExportFinanceCSV(r *web.Request) *web.Response {
	qs := r.URL.Query()
	poolID, _ := strconv.ParseInt(qs.Get("pool_id"), 10, 64)
	rep, err := services.From(r).BuildFinanceReport(r, qs.Get("from"), qs.Get("to"), poolID)
	if err != nil {
		return web.Fail(err)
	}

	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM for Excel
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Laporan Keuangan Lintas Eksekutif", rep.FromDate + " s/d " + rep.ToDate})
	_ = w.Write([]string{"Total Omzet", strconv.FormatInt(rep.TotalRevenue, 10)})
	_ = w.Write([]string{"Total Penumpang", strconv.FormatInt(rep.TotalPassengers, 10)})
	_ = w.Write([]string{"Okupansi (%)", fmt.Sprintf("%.2f", rep.OccupancyPercent)})
	_ = w.Write([]string{"Kas Masuk", strconv.FormatInt(rep.TotalCashIn, 10)})
	_ = w.Write([]string{"Biaya Operasional", strconv.FormatInt(rep.TotalExpenses, 10)})
	_ = w.Write([]string{"Laba Bersih", strconv.FormatInt(rep.NetProfit, 10)})
	_ = w.Write([]string{})
	_ = w.Write([]string{"Tanggal", "Kas Masuk", "Biaya Keluar", "Arus Kas Bersih"})
	for _, pt := range rep.CashflowTimeline {
		_ = w.Write([]string{pt.Date, strconv.FormatInt(pt.CashIn, 10), strconv.FormatInt(pt.CashOut, 10), strconv.FormatInt(pt.Net, 10)})
	}
	w.Flush()

	csvData := buf.Bytes()
	return web.Stream(func(w io.Writer) error {
		_, writeErr := bytes.NewReader(csvData).WriteTo(w)
		return writeErr
	}).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Content-Disposition", fmt.Sprintf("attachment; filename=\"laporan-keuangan-%s-%s.csv\"", rep.FromDate, rep.ToDate))
}
