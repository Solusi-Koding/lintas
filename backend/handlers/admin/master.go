package admin

import (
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

// --- Pools ---

func ListPools(r *web.Request) *web.Response {
	rows, err := db.Table("pools").OrderByDesc("is_hub").OrderBy("city").Get[models.Pool](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"pools": rows})
}

type PoolForm struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	City       string `json:"city"`
	Province   string `json:"province"`
	Address    string `json:"address"`
	Phone      string `json:"phone"`
	Facilities string `json:"facilities"`
	IsHub      bool   `json:"is_hub"`
	IsActive   bool   `json:"is_active"`
}

func (f *PoolForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(16)),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.City, rule.Required, rule.Max(80)),
		rule.Field(&f.Province, rule.Required, rule.Max(80)),
		rule.Field(&f.Address, rule.Required),
		rule.Field(&f.Phone, rule.Required, rule.Max(40)),
	)
}

func CreatePool(r *web.Request) *web.Response {
	form, err := r.Validate[PoolForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	id, err := db.Table("pools").InsertGetID(r, db.Values{
		"code":       strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":       form.Name,
		"city":       form.City,
		"province":   form.Province,
		"address":    form.Address,
		"phone":      form.Phone,
		"facilities": form.Facilities,
		"is_hub":     form.IsHub,
		"is_active":  form.IsActive,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode pool sudah digunakan.")
		}
		return web.Fail(err)
	}
	pool, err := db.Table("pools").Find[models.Pool](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"pool": pool})
}

func UpdatePool(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[PoolForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("pools").Where("id", "=", id).Update(r, db.Values{
		"code":       strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":       form.Name,
		"city":       form.City,
		"province":   form.Province,
		"address":    form.Address,
		"phone":      form.Phone,
		"facilities": form.Facilities,
		"is_hub":     form.IsHub,
		"is_active":  form.IsActive,
		"updated_at": time.Now(),
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode pool sudah digunakan.")
		}
		return web.Fail(err)
	}
	pool, err := db.Table("pools").Find[models.Pool](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"pool": pool})
}

func DeletePool(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	cnt, err := db.Table("routes").Where("origin_pool_id", "=", id).OrWhere("destination_pool_id", "=", id).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if cnt > 0 {
		return web.Invalid("pool", "Pool masih terhubung dengan rute perjalanan.")
	}
	if _, err := db.Table("pools").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// --- Fleet Classes ---

func ListFleetClasses(r *web.Request) *web.Response {
	rows, err := db.Table("fleet_classes").OrderBy("seat_capacity").Get[models.FleetClass](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"fleet_classes": rows})
}

type FleetClassForm struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	SeatCapacity int    `json:"seat_capacity"`
	SeatLayout   string `json:"seat_layout"`
	Amenities    string `json:"amenities"`
	IsActive     bool   `json:"is_active"`
}

func (f *FleetClassForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(16)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.SeatCapacity, rule.Required, rule.Min(2), rule.Max(45)),
		rule.Field(&f.SeatLayout, rule.Required),
	)
}

func CreateFleetClass(r *web.Request) *web.Response {
	form, err := r.Validate[FleetClassForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(services.ExtractSeatNumbers(form.SeatLayout)) == 0 {
		return web.Invalid("seat_layout", "JSON seat_layout tidak valid atau tidak memiliki kursi penumpang.")
	}
	now := time.Now()
	id, err := db.Table("fleet_classes").InsertGetID(r, db.Values{
		"code":          strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":          form.Name,
		"description":   form.Description,
		"seat_capacity": form.SeatCapacity,
		"seat_layout":   form.SeatLayout,
		"amenities":     form.Amenities,
		"is_active":     form.IsActive,
		"created_at":    now,
		"updated_at":    now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode kelas sudah digunakan.")
		}
		return web.Fail(err)
	}
	fc, err := db.Table("fleet_classes").Find[models.FleetClass](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"fleet_class": fc})
}

func UpdateFleetClass(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[FleetClassForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(services.ExtractSeatNumbers(form.SeatLayout)) == 0 {
		return web.Invalid("seat_layout", "JSON seat_layout tidak valid.")
	}
	if _, err := db.Table("fleet_classes").Where("id", "=", id).Update(r, db.Values{
		"code":          strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":          form.Name,
		"description":   form.Description,
		"seat_capacity": form.SeatCapacity,
		"seat_layout":   form.SeatLayout,
		"amenities":     form.Amenities,
		"is_active":     form.IsActive,
		"updated_at":    time.Now(),
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode kelas sudah digunakan.")
		}
		return web.Fail(err)
	}
	fc, err := db.Table("fleet_classes").Find[models.FleetClass](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"fleet_class": fc})
}

// --- Vehicles ---

func ListVehicles(r *web.Request) *web.Response {
	rows, err := db.Select[models.VehicleDetail](r, `
		SELECT v.*, fc.code AS fleet_class_code, fc.name AS fleet_class_name, COALESCE(p.name, '-') AS home_pool_name
		FROM vehicles v
		JOIN fleet_classes fc ON fc.id = v.fleet_class_id
		LEFT JOIN pools p ON p.id = v.home_pool_id
		ORDER BY v.code ASC`)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"vehicles": rows})
}

type VehicleForm struct {
	Code         string `json:"code"`
	PlateNumber  string `json:"plate_number"`
	Model        string `json:"model"`
	FleetClassID int64  `json:"fleet_class_id"`
	HomePoolID   *int64 `json:"home_pool_id"`
	SeatCapacity int    `json:"seat_capacity"`
	Year         int    `json:"year"`
	Status       string `json:"status"`
	Notes        string `json:"notes"`
}

func (f *VehicleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(20)),
		rule.Field(&f.PlateNumber, rule.Required, rule.Max(20)),
		rule.Field(&f.Model, rule.Required, rule.Max(100)),
		rule.Field(&f.FleetClassID, rule.Required, rule.Min(1)),
		rule.Field(&f.Status, rule.Required, rule.In("active", "maintenance", "inactive")),
	)
}

func CreateVehicle(r *web.Request) *web.Response {
	form, err := r.Validate[VehicleForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.HomePoolID != nil && *form.HomePoolID <= 0 {
		form.HomePoolID = nil
	}
	fc, err := db.Table("fleet_classes").Find[models.FleetClass](r, form.FleetClassID)
	if err != nil {
		return web.Invalid("fleet_class_id", "Kelas armada tidak ditemukan.")
	}
	cap := form.SeatCapacity
	if cap <= 0 {
		cap = fc.SeatCapacity
	}
	now := time.Now()
	id, err := db.Table("vehicles").InsertGetID(r, db.Values{
		"code":           strings.ToUpper(strings.TrimSpace(form.Code)),
		"plate_number":   strings.ToUpper(strings.TrimSpace(form.PlateNumber)),
		"model":          form.Model,
		"fleet_class_id": form.FleetClassID,
		"home_pool_id":   form.HomePoolID,
		"seat_capacity":  cap,
		"year":           form.Year,
		"status":         form.Status,
		"notes":          form.Notes,
		"created_at":     now,
		"updated_at":     now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("plate_number", "Kode unit atau plat nomor sudah terdaftar.")
		}
		return web.Fail(err)
	}
	v, err := db.Table("vehicles").Find[models.Vehicle](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"vehicle": v})
}

func UpdateVehicle(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[VehicleForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.HomePoolID != nil && *form.HomePoolID <= 0 {
		form.HomePoolID = nil
	}
	if _, err := db.Table("vehicles").Where("id", "=", id).Update(r, db.Values{
		"code":           strings.ToUpper(strings.TrimSpace(form.Code)),
		"plate_number":   strings.ToUpper(strings.TrimSpace(form.PlateNumber)),
		"model":          form.Model,
		"fleet_class_id": form.FleetClassID,
		"home_pool_id":   form.HomePoolID,
		"seat_capacity":  form.SeatCapacity,
		"year":           form.Year,
		"status":         form.Status,
		"notes":          form.Notes,
		"updated_at":     time.Now(),
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("plate_number", "Kode unit atau plat nomor sudah digunakan unit lain.")
		}
		return web.Fail(err)
	}
	v, err := db.Table("vehicles").Find[models.Vehicle](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"vehicle": v})
}

func DeleteVehicle(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	cnt, err := db.Table("schedules").Where("vehicle_id", "=", id).Where("status", "!=", "cancelled").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if cnt > 0 {
		return web.Invalid("vehicle", "Unit armada masih terpasang pada jadwal keberangkatan.")
	}
	if _, err := db.Table("vehicles").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// --- Drivers ---

func ListDrivers(r *web.Request) *web.Response {
	rows, err := db.Select[models.DriverDetail](r, `
		SELECT d.*, COALESCE(p.name, '-') AS pool_name
		FROM drivers d
		LEFT JOIN pools p ON p.id = d.pool_id
		ORDER BY d.code ASC`)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"drivers": rows})
}

type DriverForm struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	Phone         string `json:"phone"`
	LicenseNumber string `json:"license_number"`
	LicenseExpiry string `json:"license_expiry"`
	PoolID        *int64 `json:"pool_id"`
	Status        string `json:"status"`
	Notes         string `json:"notes"`
}

func (f *DriverForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(20)),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Phone, rule.Required, rule.Max(40)),
		rule.Field(&f.LicenseNumber, rule.Required, rule.Max(50)),
		rule.Field(&f.Status, rule.Required, rule.In("active", "off_duty", "inactive")),
	)
}

func CreateDriver(r *web.Request) *web.Response {
	form, err := r.Validate[DriverForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.PoolID != nil && *form.PoolID <= 0 {
		form.PoolID = nil
	}
	now := time.Now()
	id, err := db.Table("drivers").InsertGetID(r, db.Values{
		"code":           strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":           form.Name,
		"phone":          form.Phone,
		"license_number": form.LicenseNumber,
		"license_expiry": form.LicenseExpiry,
		"pool_id":        form.PoolID,
		"status":         form.Status,
		"notes":          form.Notes,
		"created_at":     now,
		"updated_at":     now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode pengemudi sudah digunakan.")
		}
		return web.Fail(err)
	}
	d, err := db.Table("drivers").Find[models.Driver](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"driver": d})
}

func UpdateDriver(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[DriverForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.PoolID != nil && *form.PoolID <= 0 {
		form.PoolID = nil
	}
	if _, err := db.Table("drivers").Where("id", "=", id).Update(r, db.Values{
		"code":           strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":           form.Name,
		"phone":          form.Phone,
		"license_number": form.LicenseNumber,
		"license_expiry": form.LicenseExpiry,
		"pool_id":        form.PoolID,
		"status":         form.Status,
		"notes":          form.Notes,
		"updated_at":     time.Now(),
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode pengemudi sudah digunakan pengemudi lain.")
		}
		return web.Fail(err)
	}
	d, err := db.Table("drivers").Find[models.Driver](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"driver": d})
}

func DeleteDriver(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	cnt, err := db.Table("schedules").Where("driver_id", "=", id).Where("status", "!=", "cancelled").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if cnt > 0 {
		return web.Invalid("driver", "Pengemudi masih ditugaskan pada jadwal keberangkatan.")
	}
	if _, err := db.Table("drivers").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// --- Routes (Trayek & Tarif) ---

func ListRoutes(r *web.Request) *web.Response {
	rows, err := db.Select[models.RouteDetail](r, `
		SELECT r.*,
			op.code AS origin_pool_code, op.name AS origin_pool_name, op.city AS origin_city,
			dp.code AS destination_pool_code, dp.name AS destination_pool_name, dp.city AS destination_city,
			fc.code AS fleet_class_code, fc.name AS fleet_class_name, fc.seat_capacity
		FROM routes r
		JOIN pools op ON op.id = r.origin_pool_id
		JOIN pools dp ON dp.id = r.destination_pool_id
		JOIN fleet_classes fc ON fc.id = r.fleet_class_id
		ORDER BY op.city ASC, dp.city ASC, fc.seat_capacity ASC`)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"routes": rows})
}

type RouteForm struct {
	OriginPoolID      int64  `json:"origin_pool_id"`
	DestinationPoolID int64  `json:"destination_pool_id"`
	FleetClassID      int64  `json:"fleet_class_id"`
	BasePrice         int64  `json:"base_price"`
	DurationMinutes   int    `json:"duration_minutes"`
	DistanceKm        int    `json:"distance_km"`
	BoardingGate      string `json:"boarding_gate"`
	IsActive          bool   `json:"is_active"`
}

func (f *RouteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OriginPoolID, rule.Required, rule.Min(1)),
		rule.Field(&f.DestinationPoolID, rule.Required, rule.Min(1)),
		rule.Field(&f.FleetClassID, rule.Required, rule.Min(1)),
		rule.Field(&f.BasePrice, rule.Required, rule.Min(1000)),
		rule.Field(&f.DurationMinutes, rule.Required, rule.Min(15)),
	)
}

func CreateRoute(r *web.Request) *web.Response {
	form, err := r.Validate[RouteForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.OriginPoolID == form.DestinationPoolID {
		return web.Invalid("destination_pool_id", "Pool tujuan harus berbeda dengan pool asal.")
	}
	now := time.Now()
	id, err := db.Table("routes").InsertGetID(r, db.Values{
		"origin_pool_id":      form.OriginPoolID,
		"destination_pool_id": form.DestinationPoolID,
		"fleet_class_id":      form.FleetClassID,
		"base_price":          form.BasePrice,
		"duration_minutes":    form.DurationMinutes,
		"distance_km":         form.DistanceKm,
		"boarding_gate":       form.BoardingGate,
		"is_active":           form.IsActive,
		"created_at":          now,
		"updated_at":          now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("fleet_class_id", "Rute dengan asal, tujuan, dan kelas armada ini sudah ada.")
		}
		return web.Fail(err)
	}
	rt, err := db.Table("routes").Find[models.Route](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"route": rt})
}

func UpdateRoute(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[RouteForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.OriginPoolID == form.DestinationPoolID {
		return web.Invalid("destination_pool_id", "Pool tujuan harus berbeda dengan pool asal.")
	}
	if _, err := db.Table("routes").Where("id", "=", id).Update(r, db.Values{
		"origin_pool_id":      form.OriginPoolID,
		"destination_pool_id": form.DestinationPoolID,
		"fleet_class_id":      form.FleetClassID,
		"base_price":          form.BasePrice,
		"duration_minutes":    form.DurationMinutes,
		"distance_km":         form.DistanceKm,
		"boarding_gate":       form.BoardingGate,
		"is_active":           form.IsActive,
		"updated_at":          time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	rt, err := db.Table("routes").Find[models.Route](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"route": rt})
}

func DeleteRoute(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	cnt, err := db.Table("schedules").Where("route_id", "=", id).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if cnt > 0 {
		return web.Invalid("route", "Rute sudah memiliki jadwal keberangkatan.")
	}
	if _, err := db.Table("routes").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// --- Customers ---

func ListCustomers(r *web.Request) *web.Response {
	p := parsePage(r, 20)
	where := "WHERE 1=1"
	args := []any{}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (c.name LIKE ? OR c.code LIKE ? OR c.phone LIKE ?)"
		args = append(args, like, like, like)
	}
	if typ := strings.TrimSpace(r.URL.Query().Get("type")); typ != "" {
		where += " AND c.type = ?"
		args = append(args, typ)
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, "SELECT COUNT(*) AS total FROM customers c "+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	queryArgs := append(append([]any{}, args...), p.PerPage, p.Offset)
	rows, err := db.Select[models.CustomerSummary](r, `
		SELECT c.*,
			COALESCE((SELECT SUM(b.total_amount - b.paid_amount) FROM bookings b WHERE b.customer_id = c.id AND b.status != 'cancelled' AND b.payment_status != 'paid'), 0) AS outstanding_balance,
			COALESCE((SELECT COUNT(*) FROM bookings b WHERE b.customer_id = c.id AND b.status != 'cancelled'), 0) AS total_bookings
		FROM customers c
		`+where+`
		ORDER BY c.id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"customers": rows,
		"meta":      buildMeta(p, cnt.Total),
	})
}

type CustomerForm struct {
	Code             string `json:"code"`
	Name             string `json:"name"`
	Type             string `json:"type"`
	ContactPerson    string `json:"contact_person"`
	Phone            string `json:"phone"`
	Email            string `json:"email"`
	Address          string `json:"address"`
	City             string `json:"city"`
	IDNumber         string `json:"id_number"`
	CreditLimit      int64  `json:"credit_limit"`
	PaymentTermsDays int    `json:"payment_terms_days"`
	IsActive         bool   `json:"is_active"`
}

func (f *CustomerForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Type, rule.Required, rule.In("individual", "corporate")),
		rule.Field(&f.Phone, rule.Required, rule.Max(40)),
	)
}

func CreateCustomer(r *web.Request) *web.Response {
	form, err := r.Validate[CustomerForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	code := strings.ToUpper(strings.TrimSpace(form.Code))
	if code == "" {
		var errGen error
		code, errGen = services.GenerateDocNumber(r, "customers", "code", "PAS", now)
		if errGen != nil {
			return web.Fail(errGen)
		}
	}
	id, err := db.Table("customers").InsertGetID(r, db.Values{
		"code":               code,
		"name":               form.Name,
		"type":               form.Type,
		"contact_person":     form.ContactPerson,
		"phone":              form.Phone,
		"email":              form.Email,
		"address":            form.Address,
		"city":               form.City,
		"id_number":          form.IDNumber,
		"credit_limit":       form.CreditLimit,
		"payment_terms_days": form.PaymentTermsDays,
		"is_active":          form.IsActive,
		"created_at":         now,
		"updated_at":         now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode pelanggan sudah digunakan.")
		}
		return web.Fail(err)
	}
	cust, err := db.Table("customers").Find[models.Customer](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"customer": cust})
}

func UpdateCustomer(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[CustomerForm]()
	if err != nil {
		return web.Fail(err)
	}
	vals := db.Values{
		"name":               form.Name,
		"type":               form.Type,
		"contact_person":     form.ContactPerson,
		"phone":              form.Phone,
		"email":              form.Email,
		"address":            form.Address,
		"city":               form.City,
		"id_number":          form.IDNumber,
		"credit_limit":       form.CreditLimit,
		"payment_terms_days": form.PaymentTermsDays,
		"is_active":          form.IsActive,
		"updated_at":         time.Now(),
	}
	if strings.TrimSpace(form.Code) != "" {
		vals["code"] = strings.ToUpper(strings.TrimSpace(form.Code))
	}
	if _, err := db.Table("customers").Where("id", "=", id).Update(r, vals); err != nil {
		return web.Fail(err)
	}
	cust, err := db.Table("customers").Find[models.Customer](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"customer": cust})
}

func DeleteCustomer(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	cnt, err := db.Table("bookings").Where("customer_id", "=", id).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if cnt > 0 {
		return web.Invalid("customer", "Pelanggan memiliki riwayat pemesanan dan tidak dapat dihapus.")
	}
	if _, err := db.Table("customers").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// --- Settings ---

func GetSettings(r *web.Request) *web.Response {
	s, err := db.Table("company_settings").First[models.CompanySetting](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"settings": s})
}

type SettingsForm struct {
	CompanyName       string `json:"company_name"`
	Tagline           string `json:"tagline"`
	Description       string `json:"description"`
	Address           string `json:"address"`
	City              string `json:"city"`
	Phone             string `json:"phone"`
	Whatsapp          string `json:"whatsapp"`
	Email             string `json:"email"`
	Website           string `json:"website"`
	NPWP              string `json:"npwp"`
	BankName          string `json:"bank_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountHolder string `json:"bank_account_holder"`
	BookingPrefix     string `json:"booking_prefix"`
	InvoicePrefix     string `json:"invoice_prefix"`
	CancellationHours int    `json:"cancellation_hours"`
	SeatHoldMinutes   int    `json:"seat_hold_minutes"`
	LogoInDocs        bool   `json:"logo_in_docs"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CompanyName, rule.Required, rule.Max(150)),
		rule.Field(&f.BookingPrefix, rule.Required, rule.Max(8)),
		rule.Field(&f.InvoicePrefix, rule.Required, rule.Max(8)),
	)
}

func UpdateSettings(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	cur, err := db.Table("company_settings").First[models.CompanySetting](r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("company_settings").Where("id", "=", cur.ID).Update(r, db.Values{
		"company_name":        form.CompanyName,
		"tagline":             form.Tagline,
		"description":         form.Description,
		"address":             form.Address,
		"city":                form.City,
		"phone":               form.Phone,
		"whatsapp":            form.Whatsapp,
		"email":               form.Email,
		"website":             form.Website,
		"npwp":                form.NPWP,
		"bank_name":           form.BankName,
		"bank_account_number": form.BankAccountNumber,
		"bank_account_holder": form.BankAccountHolder,
		"booking_prefix":      strings.ToUpper(strings.TrimSpace(form.BookingPrefix)),
		"invoice_prefix":      strings.ToUpper(strings.TrimSpace(form.InvoicePrefix)),
		"cancellation_hours":  form.CancellationHours,
		"seat_hold_minutes":   form.SeatHoldMinutes,
		"logo_in_docs":        form.LogoInDocs,
		"updated_at":          time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	updated, err := db.Table("company_settings").Find[models.CompanySetting](r, cur.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"settings": updated})
}
