package seeders

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"lintas/models"
	"lintas/services"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	now := time.Now()
	today := now.Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")

	// 1. Company Settings
	existingSettings, err := db.Table("company_settings").Count(ctx)
	if err != nil {
		return err
	}
	if existingSettings == 0 {
		if err := db.Table("company_settings").Insert(ctx, db.Values{
			"company_name":        "Lintas Eksekutif",
			"tagline":             "Shuttle Antar-Kota Tepat Waktu, Kursi Nyaman, Berangkat Setiap Jam",
			"description":         "Operator shuttle eksekutif antar-kota di Pulau Jawa dengan jadwal keberangkatan pasti, kabin captain seat, pemilihan kursi langsung, dan e-ticket QR tanpa antre.",
			"address":             "Jl. HR Rasuna Said Kav. B-12, Kuningan, Jakarta Selatan",
			"city":                "Jakarta",
			"phone":               "(021) 5099-4400",
			"whatsapp":            "0812-8899-4400",
			"email":               "halo@lintastravel.id",
			"website":             "https://lintastravel.id",
			"npwp":                "02.451.890.1-011.000",
			"bank_name":           "Bank BCA",
			"bank_account_number": "7710-2288-9900",
			"bank_account_holder": "PT Lintas Perjalanan Nusantara",
			"booking_prefix":      "LNT",
			"invoice_prefix":      "INV",
			"cancellation_hours":  6,
			"seat_hold_minutes":   15,
			"created_at":          now,
			"updated_at":          now,
		}); err != nil {
			return err
		}
	}

	// 2. Pools (Departure & Arrival Terminals)
	type poolSeed struct {
		Code       string
		Name       string
		City       string
		Province   string
		Address    string
		Phone      string
		Facilities string
		IsHub      bool
	}
	poolSeeds := []poolSeed{
		{Code: "JKT-KNG", Name: "Pool Kuningan Jakarta", City: "Jakarta", Province: "DKI Jakarta", Address: "Jl. HR Rasuna Said Kav. B-12, Kuningan, Jakarta Selatan", Phone: "021-5099-4401", Facilities: "Lounge AC, Wi-Fi, Mushola, Kopi Gratis, Valet", IsHub: true},
		{Code: "JKT-BKS", Name: "Pool Bekasi Barat", City: "Bekasi", Province: "Jawa Barat", Address: "Jl. Ahmad Yani No. 28, Margajaya, Bekasi Barat", Phone: "021-8895-2100", Facilities: "Lounge AC, Parkir Motor, Mushola", IsHub: false},
		{Code: "BDG-PST", Name: "Pool Pasteur Bandung", City: "Bandung", Province: "Jawa Barat", Address: "Jl. Dr. Djunjunan No. 114, Pasteur, Bandung", Phone: "022-8601-3300", Facilities: "Lounge AC, Wi-Fi, Penitipan Tas, Kafe", IsHub: true},
		{Code: "SMG-PND", Name: "Pool Pandanaran Semarang", City: "Semarang", Province: "Jawa Tengah", Address: "Jl. Pandanaran No. 64, Mugassari, Semarang", Phone: "024-8412-7700", Facilities: "Lounge AC, Mushola, Wi-Fi", IsHub: true},
		{Code: "YOG-JMB", Name: "Pool Jombor Yogyakarta", City: "Yogyakarta", Province: "DI Yogyakarta", Address: "Jl. Magelang KM 6.5, Sinduadi, Sleman", Phone: "0274-623-910", Facilities: "Lounge AC, Ruang Tunggu VIP, Mushola", IsHub: false},
		{Code: "SBY-WRU", Name: "Pool Waru Surabaya", City: "Surabaya", Province: "Jawa Timur", Address: "Jl. Letjen Sutoyo No. 102, Bungurasih, Waru", Phone: "031-8542-6600", Facilities: "Lounge AC, Parkir Luas, Mushola, Wi-Fi", IsHub: true},
	}

	poolIDs := map[string]int64{}
	for _, p := range poolSeeds {
		existing, err := db.Table("pools").Where("code", "=", p.Code).First[models.Pool](ctx)
		if err == nil {
			poolIDs[p.Code] = existing.ID
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		id, err := db.Table("pools").InsertGetID(ctx, db.Values{
			"code":       p.Code,
			"name":       p.Name,
			"city":       p.City,
			"province":   p.Province,
			"address":    p.Address,
			"phone":      p.Phone,
			"facilities": p.Facilities,
			"is_hub":     p.IsHub,
			"is_active":  true,
			"created_at": now,
			"updated_at": now,
		})
		if err != nil {
			return err
		}
		poolIDs[p.Code] = id
	}

	// 3. Staff & Admin Users
	if err := ensureUser(ctx, "Administrator Lintas", "admin@lintas.id", "password", "admin", poolIDs["JKT-KNG"], now); err != nil {
		return err
	}
	if err := ensureUser(ctx, "Staf Keuangan", "finance@lintas.id", "password", "finance", poolIDs["JKT-KNG"], now); err != nil {
		return err
	}
	if err := ensureUser(ctx, "Petugas Pool Pasteur", "ops.bdg@lintas.id", "password", "operator", poolIDs["BDG-PST"], now); err != nil {
		return err
	}

	// 4. Fleet Classes (Cabin configurations)
	classSeeds := []struct {
		Code      string
		Name      string
		Desc      string
		Capacity  int
		Layout    string
		Amenities string
	}{
		{
			Code:      "EXEC",
			Name:      "Executive Captain Seat",
			Desc:      "Kabin 8 kursi captain seat kulit dengan ruang kaki lega dan sandaran rebah 135 derajat untuk rute menengah.",
			Capacity:  8,
			Layout:    `{"cols":3,"rows":[["DRIVER","","1A"],["2A","","2B"],["3A","","3B"],["4A","4B","4C"]]}`,
			Amenities: "Captain Seat, USB-C Fast Charging, Snack & Air Mineral, Wi-Fi",
		},
		{
			Code:      "PREM",
			Name:      "Suite Premier 6-Seat",
			Desc:      "Kabin privat 6 kursi konfigurasi 1-1 dengan legrest penuh dan sekat nyaman untuk perjalanan jarak jauh.",
			Capacity:  6,
			Layout:    `{"cols":3,"rows":[["DRIVER","","1A"],["2A","","2B"],["3A","","3B"],["4A","",""]]}`,
			Amenities: "Legrest Penuh, Bantal & Selimut, Port AC/USB-C, Prioritas Lounge",
		},
		{
			Code:      "REG",
			Name:      "Reguler Commuter Shuttle",
			Desc:      "Shuttle harian 12 kursi ber-AC dingin dengan frekuensi keberangkatan tiap jam di koridor padat.",
			Capacity:  12,
			Layout:    `{"cols":3,"rows":[["DRIVER","","1A"],["2A","2B","2C"],["3A","","3B"],["4A","4B","4C"],["5A","5B","5C"]]}`,
			Amenities: "AC Kabin Dingin, Port USB, Air Mineral, Bagasi Kabin 15kg",
		},
	}

	classIDs := map[string]int64{}
	for _, c := range classSeeds {
		existing, err := db.Table("fleet_classes").Where("code", "=", c.Code).First[models.FleetClass](ctx)
		if err == nil {
			classIDs[c.Code] = existing.ID
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		id, err := db.Table("fleet_classes").InsertGetID(ctx, db.Values{
			"code":          c.Code,
			"name":          c.Name,
			"description":   c.Desc,
			"seat_capacity": c.Capacity,
			"seat_layout":   c.Layout,
			"amenities":     c.Amenities,
			"is_active":     true,
			"created_at":    now,
			"updated_at":    now,
		})
		if err != nil {
			return err
		}
		classIDs[c.Code] = id
	}

	// 5. Vehicles
	vehicleSeeds := []struct {
		Code      string
		Plate     string
		Model     string
		ClassCode string
		PoolCode  string
		Capacity  int
		Year      int
	}{
		{Code: "LNT-01", Plate: "B 7101 LNT", Model: "Toyota Hiace Premio Luxury", ClassCode: "EXEC", PoolCode: "JKT-KNG", Capacity: 8, Year: 2025},
		{Code: "LNT-02", Plate: "D 7204 LNT", Model: "Toyota Hiace Premio Luxury", ClassCode: "EXEC", PoolCode: "BDG-PST", Capacity: 8, Year: 2025},
		{Code: "LNT-03", Plate: "B 7308 LNT", Model: "Mercedes-Benz Sprinter Suite", ClassCode: "PREM", PoolCode: "JKT-KNG", Capacity: 6, Year: 2024},
		{Code: "LNT-04", Plate: "H 7412 LNT", Model: "Mercedes-Benz Sprinter Suite", ClassCode: "PREM", PoolCode: "SMG-PND", Capacity: 6, Year: 2024},
		{Code: "LNT-05", Plate: "D 7509 LNT", Model: "Toyota Hiace Commuter", ClassCode: "REG", PoolCode: "BDG-PST", Capacity: 12, Year: 2024},
		{Code: "LNT-06", Plate: "L 7615 LNT", Model: "Toyota Hiace Commuter", ClassCode: "REG", PoolCode: "SBY-WRU", Capacity: 12, Year: 2024},
	}

	vehicleIDs := map[string]int64{}
	for _, v := range vehicleSeeds {
		existing, err := db.Table("vehicles").Where("code", "=", v.Code).First[models.Vehicle](ctx)
		if err == nil {
			vehicleIDs[v.Code] = existing.ID
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		id, err := db.Table("vehicles").InsertGetID(ctx, db.Values{
			"code":           v.Code,
			"plate_number":   v.Plate,
			"model":          v.Model,
			"fleet_class_id": classIDs[v.ClassCode],
			"home_pool_id":   poolIDs[v.PoolCode],
			"seat_capacity":  v.Capacity,
			"year":           v.Year,
			"status":         "active",
			"notes":          "Inspeksi rutin berkala lulus",
			"created_at":     now,
			"updated_at":     now,
		})
		if err != nil {
			return err
		}
		vehicleIDs[v.Code] = id
	}

	// 6. Drivers
	driverSeeds := []struct {
		Code     string
		Name     string
		Phone    string
		License  string
		Expiry   string
		PoolCode string
	}{
		{Code: "DRV-01", Name: "Hendra Wijaya", Phone: "0812-3001-1101", License: "B1-UMUM-882101", Expiry: "2028-05-12", PoolCode: "JKT-KNG"},
		{Code: "DRV-02", Name: "Asep Sunandar", Phone: "0813-4002-2202", License: "B1-UMUM-882102", Expiry: "2028-09-20", PoolCode: "BDG-PST"},
		{Code: "DRV-03", Name: "Slamet Riyadi", Phone: "0815-5003-3303", License: "B2-UMUM-882103", Expiry: "2027-11-30", PoolCode: "SMG-PND"},
		{Code: "DRV-04", Name: "Bambang Sutrisno", Phone: "0817-6004-4404", License: "B1-UMUM-882104", Expiry: "2029-02-14", PoolCode: "SBY-WRU"},
		{Code: "DRV-05", Name: "Agus Pratama", Phone: "0818-7005-5505", License: "B1-UMUM-882105", Expiry: "2028-07-08", PoolCode: "JKT-KNG"},
	}

	driverIDs := map[string]int64{}
	for _, d := range driverSeeds {
		existing, err := db.Table("drivers").Where("code", "=", d.Code).First[models.Driver](ctx)
		if err == nil {
			driverIDs[d.Code] = existing.ID
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		id, err := db.Table("drivers").InsertGetID(ctx, db.Values{
			"code":           d.Code,
			"name":           d.Name,
			"phone":          d.Phone,
			"license_number": d.License,
			"license_expiry": d.Expiry,
			"pool_id":        poolIDs[d.PoolCode],
			"status":         "active",
			"notes":          "Bebas pelanggaran tol & rute Trans-Jawa",
			"created_at":     now,
			"updated_at":     now,
		})
		if err != nil {
			return err
		}
		driverIDs[d.Code] = id
	}

	// 7. Routes
	routeSeeds := []struct {
		Key        string
		Origin     string
		Dest       string
		Class      string
		Price      int64
		Duration   int
		DistanceKm int
		Gate       string
	}{
		{Key: "JKT-BDG-EXEC", Origin: "JKT-KNG", Dest: "BDG-PST", Class: "EXEC", Price: 165000, Duration: 165, DistanceKm: 152, Gate: "Peron 1"},
		{Key: "JKT-BDG-REG", Origin: "JKT-KNG", Dest: "BDG-PST", Class: "REG", Price: 125000, Duration: 180, DistanceKm: 152, Gate: "Peron 2"},
		{Key: "BDG-JKT-EXEC", Origin: "BDG-PST", Dest: "JKT-KNG", Class: "EXEC", Price: 165000, Duration: 165, DistanceKm: 152, Gate: "Peron 1"},
		{Key: "BDG-JKT-REG", Origin: "BDG-PST", Dest: "JKT-KNG", Class: "REG", Price: 125000, Duration: 180, DistanceKm: 152, Gate: "Peron 2"},
		{Key: "JKT-SMG-PREM", Origin: "JKT-KNG", Dest: "SMG-PND", Class: "PREM", Price: 320000, Duration: 330, DistanceKm: 442, Gate: "Peron VIP"},
		{Key: "SMG-JKT-PREM", Origin: "SMG-PND", Dest: "JKT-KNG", Class: "PREM", Price: 320000, Duration: 330, DistanceKm: 442, Gate: "Peron VIP"},
		{Key: "BDG-YOG-EXEC", Origin: "BDG-PST", Dest: "YOG-JMB", Class: "EXEC", Price: 275000, Duration: 390, DistanceKm: 395, Gate: "Peron 3"},
		{Key: "SMG-SBY-EXEC", Origin: "SMG-PND", Dest: "SBY-WRU", Class: "EXEC", Price: 240000, Duration: 255, DistanceKm: 348, Gate: "Peron 1"},
		{Key: "SBY-SMG-EXEC", Origin: "SBY-WRU", Dest: "SMG-PND", Class: "EXEC", Price: 240000, Duration: 255, DistanceKm: 348, Gate: "Peron 1"},
		{Key: "BKS-BDG-REG", Origin: "JKT-BKS", Dest: "BDG-PST", Class: "REG", Price: 110000, Duration: 135, DistanceKm: 128, Gate: "Peron 1"},
	}

	routeIDs := map[string]int64{}
	for _, rt := range routeSeeds {
		existing, err := db.Table("routes").
			Where("origin_pool_id", "=", poolIDs[rt.Origin]).
			Where("destination_pool_id", "=", poolIDs[rt.Dest]).
			Where("fleet_class_id", "=", classIDs[rt.Class]).
			First[models.Route](ctx)
		if err == nil {
			routeIDs[rt.Key] = existing.ID
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		id, err := db.Table("routes").InsertGetID(ctx, db.Values{
			"origin_pool_id":      poolIDs[rt.Origin],
			"destination_pool_id": poolIDs[rt.Dest],
			"fleet_class_id":      classIDs[rt.Class],
			"base_price":          rt.Price,
			"duration_minutes":    rt.Duration,
			"distance_km":         rt.DistanceKm,
			"boarding_gate":       rt.Gate,
			"is_active":           true,
			"created_at":          now,
			"updated_at":          now,
		})
		if err != nil {
			return err
		}
		routeIDs[rt.Key] = id
	}

	// 8. Customers (Corporate & Loyal Passengers)
	customerSeeds := []struct {
		Code   string
		Name   string
		Type   string
		Pic    string
		Phone  string
		Email  string
		Addr   string
		City   string
		Limit  int64
		Terms  int
	}{
		{Code: "PAS-001", Name: "PT Artha Konsultan Digital", Type: "corporate", Pic: "Nadia Permata", Phone: "021-5501-8899", Email: "travel@arthadigital.co.id", Addr: "Menara Kuningan Lt. 14, Jakarta Selatan", City: "Jakarta", Limit: 30000000, Terms: 14},
		{Code: "PAS-002", Name: "CV Sinar Pagi Kreatif", Type: "corporate", Pic: "Bagas Pradipta", Phone: "022-7201-4455", Email: "finance@sinarpagi.id", Addr: "Jl. Dago No. 92, Bandung", City: "Bandung", Limit: 15000000, Terms: 14},
		{Code: "PAS-003", Name: "Raka Pratama", Type: "individual", Pic: "Raka Pratama", Phone: "0812-7788-1122", Email: "raka.pratama@example.com", Addr: "Kemang Timur No. 18, Jakarta Selatan", City: "Jakarta", Limit: 0, Terms: 0},
	}

	customerIDs := map[string]int64{}
	for _, c := range customerSeeds {
		existing, err := db.Table("customers").Where("code", "=", c.Code).First[models.Customer](ctx)
		if err == nil {
			customerIDs[c.Code] = existing.ID
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		id, err := db.Table("customers").InsertGetID(ctx, db.Values{
			"code":               c.Code,
			"name":               c.Name,
			"type":               c.Type,
			"contact_person":     c.Pic,
			"phone":              c.Phone,
			"email":              c.Email,
			"address":            c.Addr,
			"city":               c.City,
			"credit_limit":       c.Limit,
			"payment_terms_days": c.Terms,
			"is_active":          true,
			"created_at":         now,
			"updated_at":         now,
		})
		if err != nil {
			return err
		}
		customerIDs[c.Code] = id
	}

	// 9. Schedules (only seed if schedules table is empty)
	schedCount, err := db.Table("schedules").Count(ctx)
	if err != nil {
		return err
	}
	if schedCount == 0 {
		schedSeeds := []struct {
			RouteKey string
			Vehicle  string
			Driver   string
			Date     string
			DepTime  string
			Duration int
			Price    int64
			Seats    int
			Status   string
		}{
			{RouteKey: "JKT-BDG-EXEC", Vehicle: "LNT-01", Driver: "DRV-01", Date: today, DepTime: "07:00", Duration: 165, Price: 165000, Seats: 8, Status: "departed"},
			{RouteKey: "JKT-BDG-EXEC", Vehicle: "LNT-02", Driver: "DRV-05", Date: today, DepTime: "10:00", Duration: 165, Price: 165000, Seats: 8, Status: "boarding"},
			{RouteKey: "JKT-BDG-REG", Vehicle: "LNT-05", Driver: "DRV-02", Date: today, DepTime: "13:30", Duration: 180, Price: 125000, Seats: 12, Status: "scheduled"},
			{RouteKey: "JKT-BDG-EXEC", Vehicle: "LNT-01", Driver: "DRV-01", Date: today, DepTime: "17:00", Duration: 165, Price: 165000, Seats: 8, Status: "scheduled"},
			{RouteKey: "BDG-JKT-EXEC", Vehicle: "LNT-02", Driver: "DRV-02", Date: today, DepTime: "09:00", Duration: 165, Price: 165000, Seats: 8, Status: "scheduled"},
			{RouteKey: "BDG-JKT-REG", Vehicle: "LNT-05", Driver: "DRV-02", Date: today, DepTime: "15:00", Duration: 180, Price: 125000, Seats: 12, Status: "scheduled"},
			{RouteKey: "JKT-SMG-PREM", Vehicle: "LNT-03", Driver: "DRV-03", Date: today, DepTime: "20:00", Duration: 330, Price: 320000, Seats: 6, Status: "scheduled"},
			{RouteKey: "BDG-YOG-EXEC", Vehicle: "LNT-02", Driver: "DRV-02", Date: today, DepTime: "19:30", Duration: 390, Price: 275000, Seats: 8, Status: "scheduled"},
			{RouteKey: "SMG-SBY-EXEC", Vehicle: "LNT-04", Driver: "DRV-03", Date: today, DepTime: "14:00", Duration: 255, Price: 240000, Seats: 8, Status: "scheduled"},
			{RouteKey: "BKS-BDG-REG", Vehicle: "LNT-05", Driver: "DRV-05", Date: today, DepTime: "16:00", Duration: 135, Price: 110000, Seats: 12, Status: "scheduled"},
			// Tomorrow schedules
			{RouteKey: "JKT-BDG-EXEC", Vehicle: "LNT-01", Driver: "DRV-01", Date: tomorrow, DepTime: "07:00", Duration: 165, Price: 165000, Seats: 8, Status: "scheduled"},
			{RouteKey: "JKT-BDG-EXEC", Vehicle: "LNT-02", Driver: "DRV-05", Date: tomorrow, DepTime: "10:00", Duration: 165, Price: 165000, Seats: 8, Status: "scheduled"},
			{RouteKey: "JKT-SMG-PREM", Vehicle: "LNT-03", Driver: "DRV-03", Date: tomorrow, DepTime: "08:30", Duration: 330, Price: 320000, Seats: 6, Status: "scheduled"},
			{RouteKey: "BDG-YOG-EXEC", Vehicle: "LNT-02", Driver: "DRV-02", Date: tomorrow, DepTime: "08:00", Duration: 390, Price: 275000, Seats: 8, Status: "scheduled"},
			{RouteKey: "SMG-SBY-EXEC", Vehicle: "LNT-04", Driver: "DRV-04", Date: tomorrow, DepTime: "09:00", Duration: 255, Price: 240000, Seats: 8, Status: "scheduled"},
		}

		createdSchedIDs := make([]int64, 0, len(schedSeeds))
		for _, sc := range schedSeeds {
			code, err := services.GenerateScheduleCode(ctx, sc.Date, now)
			if err != nil {
				return err
			}
			vID := vehicleIDs[sc.Vehicle]
			dID := driverIDs[sc.Driver]
			id, err := db.Table("schedules").InsertGetID(ctx, db.Values{
				"schedule_code":  code,
				"route_id":       routeIDs[sc.RouteKey],
				"vehicle_id":     vID,
				"driver_id":      dID,
				"departure_date": sc.Date,
				"departure_time": sc.DepTime,
				"arrival_time":   services.ComputeArrivalTime(sc.DepTime, sc.Duration),
				"price":          sc.Price,
				"total_seats":    sc.Seats,
				"status":         sc.Status,
				"created_at":     now,
				"updated_at":     now,
			})
			if err != nil {
				return err
			}
			createdSchedIDs = append(createdSchedIDs, id)
		}

		// 10. Seed sample bookings across schedules
		svc := services.Services{}
		corp1 := customerIDs["PAS-001"]
		corp2 := customerIDs["PAS-002"]
		ind3 := customerIDs["PAS-003"]

		b1, err := svc.CreateBooking(ctx, services.CreateBookingInput{
			ScheduleID:     createdSchedIDs[1],
			CustomerID:     &ind3,
			PassengerName:  "Raka Pratama",
			PassengerPhone: "0812-7788-1122",
			PassengerEmail: "raka.pratama@example.com",
			Seats: []services.SeatPassengerInput{
				{SeatNumber: "1A", PassengerName: "Raka Pratama", PassengerPhone: "0812-7788-1122"},
				{SeatNumber: "2A", PassengerName: "Dina Maharani", PassengerPhone: "0812-7788-1123"},
			},
			PaymentMethod: "qris",
			PayNow:        true,
			ReferenceNo:   "QRIS-202612-881",
		})
		if err != nil {
			return err
		}
		_, _ = db.Table("bookings").Where("id", "=", b1.ID).Update(ctx, db.Values{
			"status":        "checked_in",
			"checked_in_at": now,
			"checked_in_by": "Administrator Lintas",
		})
		_, _ = db.Table("booking_seats").Where("booking_id", "=", b1.ID).Update(ctx, db.Values{"status": "checked_in"})

		// Corporate invoice booking (unpaid, ready for invoice)
		b2, err := svc.CreateBooking(ctx, services.CreateBookingInput{
			ScheduleID:     createdSchedIDs[3],
			CustomerID:     &corp1,
			PassengerName:  "Nadia Permata",
			PassengerPhone: "0811-2233-4455",
			PassengerEmail: "travel@arthadigital.co.id",
			Seats: []services.SeatPassengerInput{
				{SeatNumber: "2A", PassengerName: "Nadia Permata", PassengerPhone: "0811-2233-4455"},
				{SeatNumber: "2B", PassengerName: "Reza Mahendra", PassengerPhone: "0811-2233-4456"},
			},
			PaymentMethod: "invoice",
			PayNow:        false,
			Notes:         "Perjalanan dinas meeting klien Bandung",
		})
		if err != nil {
			return err
		}

		// Premium sleeper booking
		if _, err := svc.CreateBooking(ctx, services.CreateBookingInput{
			ScheduleID:     createdSchedIDs[6],
			CustomerID:     &corp2,
			PassengerName:  "Bagas Pradipta",
			PassengerPhone: "0813-9900-1122",
			Seats: []services.SeatPassengerInput{
				{SeatNumber: "1A", PassengerName: "Bagas Pradipta", PassengerPhone: "0813-9900-1122"},
			},
			PaymentMethod: "transfer",
			PayNow:        true,
			ReferenceNo:   "BCA-889120",
		}); err != nil {
			return err
		}

		// Cash walk-in booking
		if _, err := svc.CreateBooking(ctx, services.CreateBookingInput{
			ScheduleID:     createdSchedIDs[2],
			PassengerName:  "Siti Nurhaliza",
			PassengerPhone: "0819-4455-6677",
			Seats: []services.SeatPassengerInput{
				{SeatNumber: "3A", PassengerName: "Siti Nurhaliza", PassengerPhone: "0819-4455-6677"},
				{SeatNumber: "3B", PassengerName: "Fajar Nugroho", PassengerPhone: "0819-4455-6678"},
			},
			PaymentMethod: "cash",
			PayNow:        true,
		}); err != nil {
			return err
		}

		// 11. Seed one corporate invoice linked to b2
		invNum, err := services.GenerateDocNumber(ctx, "invoices", "invoice_number", "INV", now)
		if err != nil {
			return err
		}
		invID, err := db.Table("invoices").InsertGetID(ctx, db.Values{
			"invoice_number":  invNum,
			"customer_id":     corp1,
			"issue_date":      today,
			"due_date":        now.AddDate(0, 0, 14).Format("2006-01-02"),
			"subtotal":        b2.TotalAmount,
			"tax_amount":      0,
			"discount_amount": 0,
			"total_amount":    b2.TotalAmount,
			"paid_amount":     0,
			"status":          "unpaid",
			"notes":           "Tagihan perjalanan dinas bulan berjalan",
			"created_at":      now,
			"updated_at":      now,
		})
		if err != nil {
			return err
		}
		_, _ = db.Table("bookings").Where("id", "=", b2.ID).Update(ctx, db.Values{"invoice_id": invID})

		// 12. Seed operational travel expenses
		expSeeds := []struct {
			PoolCode string
			Category string
			Desc     string
			Amount   int64
			Date     string
		}{
			{PoolCode: "JKT-KNG", Category: "fuel", Desc: "Pengisian Solar Dex Armada LNT-01 & LNT-03", Amount: 480000, Date: today},
			{PoolCode: "JKT-KNG", Category: "toll_parking", Desc: "Topup E-Toll Koridor Jakarta - Bandung - Semarang", Amount: 350000, Date: today},
			{PoolCode: "BDG-PST", Category: "driver_allowance", Desc: "Uang jalan & insentif ritase pengemudi shift pagi", Amount: 275000, Date: today},
			{PoolCode: "BDG-PST", Category: "amenities", Desc: "Stok air mineral & snack box kabin mingguan", Amount: 220000, Date: today},
		}
		for _, e := range expSeeds {
			expNum, err := services.GenerateDocNumber(ctx, "expenses", "expense_number", "EXP", now)
			if err != nil {
				return err
			}
			pID := poolIDs[e.PoolCode]
			if _, err := db.Table("expenses").InsertGetID(ctx, db.Values{
				"expense_number": expNum,
				"pool_id":        pID,
				"category":       e.Category,
				"description":    e.Desc,
				"amount":         e.Amount,
				"expense_date":   e.Date,
				"payment_method": "cash",
				"created_at":     now,
				"updated_at":     now,
			}); err != nil {
				return err
			}
		}
	}

	return nil
}

func ensureUser(ctx context.Context, name, email, password, role string, poolID int64, now time.Time) error {
	_, err := db.Table("users").Where("email", "=", email).First[models.User](ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	_, err = db.Table("users").InsertGetID(ctx, db.Values{
		"name":       name,
		"email":      email,
		"role":       role,
		"pool_id":    poolID,
		"password":   hashed,
		"created_at": now,
		"updated_at": now,
	})
	return err
}

var _ = fmt.Sprintf
