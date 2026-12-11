package models

import "time"

type CompanySetting struct {
	ID                int64     `db:"id" json:"id"`
	CompanyName       string    `db:"company_name" json:"company_name"`
	Tagline           string    `db:"tagline" json:"tagline"`
	Description       string    `db:"description" json:"description"`
	Address           string    `db:"address" json:"address"`
	City              string    `db:"city" json:"city"`
	Phone             string    `db:"phone" json:"phone"`
	Whatsapp          string    `db:"whatsapp" json:"whatsapp"`
	Email             string    `db:"email" json:"email"`
	Website           string    `db:"website" json:"website"`
	NPWP              string    `db:"npwp" json:"npwp"`
	BankName          string    `db:"bank_name" json:"bank_name"`
	BankAccountNumber string    `db:"bank_account_number" json:"bank_account_number"`
	BankAccountHolder string    `db:"bank_account_holder" json:"bank_account_holder"`
	LogoURL           string    `db:"logo_url" json:"logo_url"`
	LogoInDocs        bool      `db:"logo_in_docs" json:"logo_in_docs"`
	BookingPrefix     string    `db:"booking_prefix" json:"booking_prefix"`
	InvoicePrefix     string    `db:"invoice_prefix" json:"invoice_prefix"`
	CancellationHours int       `db:"cancellation_hours" json:"cancellation_hours"`
	SeatHoldMinutes   int       `db:"seat_hold_minutes" json:"seat_hold_minutes"`
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
}

type Pool struct {
	ID         int64     `db:"id" json:"id"`
	Code       string    `db:"code" json:"code"`
	Name       string    `db:"name" json:"name"`
	City       string    `db:"city" json:"city"`
	Province   string    `db:"province" json:"province"`
	Address    string    `db:"address" json:"address"`
	Phone      string    `db:"phone" json:"phone"`
	Facilities string    `db:"facilities" json:"facilities"`
	IsHub      bool      `db:"is_hub" json:"is_hub"`
	IsActive   bool      `db:"is_active" json:"is_active"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}

type FleetClass struct {
	ID           int64     `db:"id" json:"id"`
	Code         string    `db:"code" json:"code"`
	Name         string    `db:"name" json:"name"`
	Description  string    `db:"description" json:"description"`
	SeatCapacity int       `db:"seat_capacity" json:"seat_capacity"`
	SeatLayout   string    `db:"seat_layout" json:"seat_layout"`
	Amenities    string    `db:"amenities" json:"amenities"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type Vehicle struct {
	ID           int64     `db:"id" json:"id"`
	Code         string    `db:"code" json:"code"`
	PlateNumber  string    `db:"plate_number" json:"plate_number"`
	Model        string    `db:"model" json:"model"`
	FleetClassID int64     `db:"fleet_class_id" json:"fleet_class_id"`
	HomePoolID   *int64    `db:"home_pool_id" json:"home_pool_id"`
	SeatCapacity int       `db:"seat_capacity" json:"seat_capacity"`
	Year         int       `db:"year" json:"year"`
	Status       string    `db:"status" json:"status"`
	Notes        string    `db:"notes" json:"notes"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type VehicleDetail struct {
	Vehicle
	FleetClassCode string `db:"fleet_class_code" json:"fleet_class_code,omitempty"`
	FleetClassName string `db:"fleet_class_name" json:"fleet_class_name,omitempty"`
	HomePoolName   string `db:"home_pool_name" json:"home_pool_name,omitempty"`
}

type Driver struct {
	ID            int64     `db:"id" json:"id"`
	Code          string    `db:"code" json:"code"`
	Name          string    `db:"name" json:"name"`
	Phone         string    `db:"phone" json:"phone"`
	LicenseNumber string    `db:"license_number" json:"license_number"`
	LicenseExpiry string    `db:"license_expiry" json:"license_expiry"`
	PoolID        *int64    `db:"pool_id" json:"pool_id"`
	Status        string    `db:"status" json:"status"`
	Notes         string    `db:"notes" json:"notes"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

type DriverDetail struct {
	Driver
	PoolName string `db:"pool_name" json:"pool_name,omitempty"`
}

type Route struct {
	ID                int64     `db:"id" json:"id"`
	OriginPoolID      int64     `db:"origin_pool_id" json:"origin_pool_id"`
	DestinationPoolID int64     `db:"destination_pool_id" json:"destination_pool_id"`
	FleetClassID      int64     `db:"fleet_class_id" json:"fleet_class_id"`
	BasePrice         int64     `db:"base_price" json:"base_price"`
	DurationMinutes   int       `db:"duration_minutes" json:"duration_minutes"`
	DistanceKm        int       `db:"distance_km" json:"distance_km"`
	BoardingGate      string    `db:"boarding_gate" json:"boarding_gate"`
	IsActive          bool      `db:"is_active" json:"is_active"`
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
}

type RouteDetail struct {
	Route
	OriginPoolCode      string `db:"origin_pool_code" json:"origin_pool_code,omitempty"`
	OriginPoolName      string `db:"origin_pool_name" json:"origin_pool_name,omitempty"`
	OriginCity          string `db:"origin_city" json:"origin_city,omitempty"`
	DestinationPoolCode string `db:"destination_pool_code" json:"destination_pool_code,omitempty"`
	DestinationPoolName string `db:"destination_pool_name" json:"destination_pool_name,omitempty"`
	DestinationCity     string `db:"destination_city" json:"destination_city,omitempty"`
	FleetClassCode      string `db:"fleet_class_code" json:"fleet_class_code,omitempty"`
	FleetClassName      string `db:"fleet_class_name" json:"fleet_class_name,omitempty"`
	SeatCapacity        int    `db:"seat_capacity" json:"seat_capacity,omitempty"`
}

type Customer struct {
	ID               int64     `db:"id" json:"id"`
	Code             string    `db:"code" json:"code"`
	Name             string    `db:"name" json:"name"`
	Type             string    `db:"type" json:"type"`
	ContactPerson    string    `db:"contact_person" json:"contact_person"`
	Phone            string    `db:"phone" json:"phone"`
	Email            string    `db:"email" json:"email"`
	Address          string    `db:"address" json:"address"`
	City             string    `db:"city" json:"city"`
	IDNumber         string    `db:"id_number" json:"id_number"`
	CreditLimit      int64     `db:"credit_limit" json:"credit_limit"`
	PaymentTermsDays int       `db:"payment_terms_days" json:"payment_terms_days"`
	IsActive         bool      `db:"is_active" json:"is_active"`
	CreatedAt        time.Time `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time `db:"updated_at" json:"updated_at"`
}

type CustomerSummary struct {
	Customer
	OutstandingBalance int64 `db:"outstanding_balance" json:"outstanding_balance"`
	TotalBookings      int64 `db:"total_bookings" json:"total_bookings"`
}
