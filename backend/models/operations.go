package models

import "time"

type Schedule struct {
	ID            int64     `db:"id" json:"id"`
	ScheduleCode  string    `db:"schedule_code" json:"schedule_code"`
	RouteID       int64     `db:"route_id" json:"route_id"`
	VehicleID     *int64    `db:"vehicle_id" json:"vehicle_id"`
	DriverID      *int64    `db:"driver_id" json:"driver_id"`
	DepartureDate string    `db:"departure_date" json:"departure_date"`
	DepartureTime string    `db:"departure_time" json:"departure_time"`
	ArrivalTime   string    `db:"arrival_time" json:"arrival_time"`
	Price         int64     `db:"price" json:"price"`
	TotalSeats    int       `db:"total_seats" json:"total_seats"`
	Status        string    `db:"status" json:"status"`
	Notes         string    `db:"notes" json:"notes"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

type ScheduleDetail struct {
	Schedule
	OriginPoolID        int64  `db:"origin_pool_id" json:"origin_pool_id"`
	OriginPoolCode      string `db:"origin_pool_code" json:"origin_pool_code"`
	OriginPoolName      string `db:"origin_pool_name" json:"origin_pool_name"`
	OriginCity          string `db:"origin_city" json:"origin_city"`
	OriginAddress       string `db:"origin_address" json:"origin_address,omitempty"`
	DestinationPoolID   int64  `db:"destination_pool_id" json:"destination_pool_id"`
	DestinationPoolCode string `db:"destination_pool_code" json:"destination_pool_code"`
	DestinationPoolName string `db:"destination_pool_name" json:"destination_pool_name"`
	DestinationCity     string `db:"destination_city" json:"destination_city"`
	DestinationAddress  string `db:"destination_address" json:"destination_address,omitempty"`
	FleetClassID        int64  `db:"fleet_class_id" json:"fleet_class_id"`
	FleetClassCode      string `db:"fleet_class_code" json:"fleet_class_code"`
	FleetClassName      string `db:"fleet_class_name" json:"fleet_class_name"`
	SeatLayout          string `db:"seat_layout" json:"seat_layout"`
	Amenities           string `db:"amenities" json:"amenities"`
	DurationMinutes     int    `db:"duration_minutes" json:"duration_minutes"`
	DistanceKm          int    `db:"distance_km" json:"distance_km"`
	BoardingGate        string `db:"boarding_gate" json:"boarding_gate"`
	VehicleCode         string `db:"vehicle_code" json:"vehicle_code,omitempty"`
	VehiclePlate        string `db:"vehicle_plate" json:"vehicle_plate,omitempty"`
	VehicleModel        string `db:"vehicle_model" json:"vehicle_model,omitempty"`
	DriverName          string `db:"driver_name" json:"driver_name,omitempty"`
	DriverPhone         string `db:"driver_phone" json:"driver_phone,omitempty"`
	BookedSeats         int64  `db:"booked_seats" json:"booked_seats"`
	AvailableSeats      int64  `db:"available_seats" json:"available_seats"`
}

type Booking struct {
	ID             int64      `db:"id" json:"id"`
	BookingCode    string     `db:"booking_code" json:"booking_code"`
	ScheduleID     int64      `db:"schedule_id" json:"schedule_id"`
	CustomerID     *int64     `db:"customer_id" json:"customer_id"`
	InvoiceID      *int64     `db:"invoice_id" json:"invoice_id"`
	PassengerName  string     `db:"passenger_name" json:"passenger_name"`
	PassengerPhone string     `db:"passenger_phone" json:"passenger_phone"`
	PassengerEmail string     `db:"passenger_email" json:"passenger_email"`
	PickupNotes    string     `db:"pickup_notes" json:"pickup_notes"`
	PassengerCount int        `db:"passenger_count" json:"passenger_count"`
	SeatNumbers    string     `db:"seat_numbers" json:"seat_numbers"`
	TicketSubtotal int64      `db:"ticket_subtotal" json:"ticket_subtotal"`
	ServiceFee     int64      `db:"service_fee" json:"service_fee"`
	DiscountAmount int64      `db:"discount_amount" json:"discount_amount"`
	TotalAmount    int64      `db:"total_amount" json:"total_amount"`
	PaymentMethod  string     `db:"payment_method" json:"payment_method"`
	PaymentStatus  string     `db:"payment_status" json:"payment_status"`
	PaidAmount     int64      `db:"paid_amount" json:"paid_amount"`
	PaidAt         *time.Time `db:"paid_at" json:"paid_at"`
	Status         string     `db:"status" json:"status"`
	CheckedInAt    *time.Time `db:"checked_in_at" json:"checked_in_at"`
	CheckedInBy    string     `db:"checked_in_by" json:"checked_in_by"`
	Notes          string     `db:"notes" json:"notes"`
	CreatedBy      *int64     `db:"created_by" json:"created_by"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at" json:"updated_at"`
}

type BookingDetail struct {
	Booking
	ScheduleCode        string `db:"schedule_code" json:"schedule_code,omitempty"`
	DepartureDate       string `db:"departure_date" json:"departure_date,omitempty"`
	DepartureTime       string `db:"departure_time" json:"departure_time,omitempty"`
	ArrivalTime         string `db:"arrival_time" json:"arrival_time,omitempty"`
	BoardingGate        string `db:"boarding_gate" json:"boarding_gate,omitempty"`
	OriginPoolID        int64  `db:"origin_pool_id" json:"origin_pool_id,omitempty"`
	OriginPoolCode      string `db:"origin_pool_code" json:"origin_pool_code,omitempty"`
	OriginPoolName      string `db:"origin_pool_name" json:"origin_pool_name,omitempty"`
	OriginCity          string `db:"origin_city" json:"origin_city,omitempty"`
	OriginAddress       string `db:"origin_address" json:"origin_address,omitempty"`
	DestinationPoolID   int64  `db:"destination_pool_id" json:"destination_pool_id,omitempty"`
	DestinationPoolCode string `db:"destination_pool_code" json:"destination_pool_code,omitempty"`
	DestinationPoolName string `db:"destination_pool_name" json:"destination_pool_name,omitempty"`
	DestinationCity     string `db:"destination_city" json:"destination_city,omitempty"`
	DestinationAddress  string `db:"destination_address" json:"destination_address,omitempty"`
	FleetClassCode      string `db:"fleet_class_code" json:"fleet_class_code,omitempty"`
	FleetClassName      string `db:"fleet_class_name" json:"fleet_class_name,omitempty"`
	VehicleCode         string `db:"vehicle_code" json:"vehicle_code,omitempty"`
	VehiclePlate        string `db:"vehicle_plate" json:"vehicle_plate,omitempty"`
	DriverName          string `db:"driver_name" json:"driver_name,omitempty"`
	CustomerName        string `db:"customer_name" json:"customer_name,omitempty"`
	InvoiceNumber       string `db:"invoice_number" json:"invoice_number,omitempty"`
}

type BookingSeat struct {
	ID             int64     `db:"id" json:"id"`
	BookingID      int64     `db:"booking_id" json:"booking_id"`
	ScheduleID     int64     `db:"schedule_id" json:"schedule_id"`
	SeatNumber     string    `db:"seat_number" json:"seat_number"`
	PassengerName  string    `db:"passenger_name" json:"passenger_name"`
	PassengerPhone string    `db:"passenger_phone" json:"passenger_phone"`
	Status         string    `db:"status" json:"status"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}

type BookingSeatDetail struct {
	BookingSeat
	BookingCode   string `db:"booking_code" json:"booking_code"`
	PaymentMethod string `db:"payment_method" json:"payment_method"`
	PaymentStatus string `db:"payment_status" json:"payment_status"`
	BookingStatus string `db:"booking_status" json:"booking_status"`
}

type Invoice struct {
	ID             int64     `db:"id" json:"id"`
	InvoiceNumber  string    `db:"invoice_number" json:"invoice_number"`
	CustomerID     int64     `db:"customer_id" json:"customer_id"`
	IssueDate      string    `db:"issue_date" json:"issue_date"`
	DueDate        string    `db:"due_date" json:"due_date"`
	Subtotal       int64     `db:"subtotal" json:"subtotal"`
	TaxAmount      int64     `db:"tax_amount" json:"tax_amount"`
	DiscountAmount int64     `db:"discount_amount" json:"discount_amount"`
	TotalAmount    int64     `db:"total_amount" json:"total_amount"`
	PaidAmount     int64     `db:"paid_amount" json:"paid_amount"`
	Status         string    `db:"status" json:"status"`
	Notes          string    `db:"notes" json:"notes"`
	CreatedBy      *int64    `db:"created_by" json:"created_by"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}

type InvoiceDetail struct {
	Invoice
	CustomerName  string `db:"customer_name" json:"customer_name,omitempty"`
	CustomerPhone string `db:"customer_phone" json:"customer_phone,omitempty"`
	CustomerCity  string `db:"customer_city" json:"customer_city,omitempty"`
	BookingCount  int64  `db:"booking_count" json:"booking_count,omitempty"`
}

type Payment struct {
	ID            int64     `db:"id" json:"id"`
	PaymentNumber string    `db:"payment_number" json:"payment_number"`
	BookingID     *int64    `db:"booking_id" json:"booking_id"`
	InvoiceID     *int64    `db:"invoice_id" json:"invoice_id"`
	CustomerID    *int64    `db:"customer_id" json:"customer_id"`
	PoolID        *int64    `db:"pool_id" json:"pool_id"`
	Amount        int64     `db:"amount" json:"amount"`
	Method        string    `db:"method" json:"method"`
	ReferenceNo   string    `db:"reference_no" json:"reference_no"`
	PaymentDate   string    `db:"payment_date" json:"payment_date"`
	Notes         string    `db:"notes" json:"notes"`
	RecordedBy    *int64    `db:"recorded_by" json:"recorded_by"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

type PaymentDetail struct {
	Payment
	BookingCode   string `db:"booking_code" json:"booking_code,omitempty"`
	InvoiceNumber string `db:"invoice_number" json:"invoice_number,omitempty"`
	CustomerName  string `db:"customer_name" json:"customer_name,omitempty"`
}

type Expense struct {
	ID            int64     `db:"id" json:"id"`
	ExpenseNumber string    `db:"expense_number" json:"expense_number"`
	PoolID        *int64    `db:"pool_id" json:"pool_id"`
	ScheduleID    *int64    `db:"schedule_id" json:"schedule_id"`
	Category      string    `db:"category" json:"category"`
	Description   string    `db:"description" json:"description"`
	Amount        int64     `db:"amount" json:"amount"`
	ExpenseDate   string    `db:"expense_date" json:"expense_date"`
	PaymentMethod string    `db:"payment_method" json:"payment_method"`
	ReferenceNo   string    `db:"reference_no" json:"reference_no"`
	RecordedBy    *int64    `db:"recorded_by" json:"recorded_by"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

type ExpenseDetail struct {
	Expense
	PoolName     string `db:"pool_name" json:"pool_name,omitempty"`
	ScheduleCode string `db:"schedule_code" json:"schedule_code,omitempty"`
}
