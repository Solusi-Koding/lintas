package routes

import (
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"lintas/handlers/admin"
	authhandler "lintas/handlers/auth"
	"lintas/handlers/public"
	"lintas/models"
)

func requireRole(roles ...string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		user := models.CurrentUser(r)
		if user == nil {
			return web.Abort(http.StatusUnauthorized)
		}
		if !slices.Contains(roles, user.Role) {
			return web.JSON(map[string]any{"message": "Anda tidak memiliki izin untuk mengakses fitur ini."}).WithStatus(http.StatusForbidden)
		}
		return next(r)
	})
}

func API(route *routing.Router, cfg *config.Config) {
	// Public routes (Landing Profile, Search Schedules, Seat Map, Public Booking, Ticket Lookup & PDF)
	route.Get("/public/profile", public.Profile)
	route.Get("/public/schedules", public.SearchSchedules)
	route.Get("/public/schedules/{id}/seats", public.ScheduleSeats)
	route.Post("/public/bookings", public.CreateBooking)
	route.Post("/public/bookings/{code}/confirm-payment", public.ConfirmPayment)
	route.Get("/public/bookings/{code}", public.LookupTicket)
	route.Get("/public/bookings/{code}/pdf", public.TicketPDF)
	route.Get("/public/media/brand/{file}", public.BrandMedia)

	// Auth routes
	route.Post("/auth/login", authhandler.Login)
	route.Post("/auth/logout", authhandler.Logout)
	route.Middleware(auth.Authenticate{}).Get("/auth/me", authhandler.Me)

	// Protected Admin & Staff routes
	protected := route.Prefix("/admin").Middleware(auth.Authenticate{})

	protected.Get("/dashboard", admin.Dashboard)
	protected.Get("/settings", admin.GetSettings)

	// Master data reads for all staff
	protected.Get("/pools", admin.ListPools)
	protected.Get("/fleet-classes", admin.ListFleetClasses)
	protected.Get("/vehicles", admin.ListVehicles)
	protected.Get("/drivers", admin.ListDrivers)
	protected.Get("/routes", admin.ListRoutes)

	// Schedules & Trip Manifest
	protected.Get("/schedules", admin.ListSchedules)
	protected.Post("/schedules", admin.CreateSchedule)
	protected.Post("/schedules/generate", admin.GenerateSchedules)
	protected.Get("/schedules/{id}", admin.GetSchedule)
	protected.Put("/schedules/{id}", admin.UpdateSchedule)
	protected.Post("/schedules/{id}/status", admin.UpdateScheduleStatus)
	protected.Get("/schedules/{id}/manifest-pdf", admin.ScheduleManifestPDF)
	protected.Delete("/schedules/{id}", admin.DeleteSchedule)

	// Bookings & Check-in
	protected.Get("/bookings", admin.ListBookings)
	protected.Post("/bookings", admin.CreateBooking)
	protected.Get("/bookings/{id}", admin.GetBooking)
	protected.Post("/bookings/{id}/status", admin.UpdateBookingStatus)
	protected.Post("/bookings/{id}/payments", admin.RecordBookingPayment)
	protected.Get("/bookings/{id}/pdf", admin.BookingPDF)
	protected.Delete("/bookings/{id}", admin.DeleteBooking)

	// Customers
	protected.Get("/customers", admin.ListCustomers)
	protected.Post("/customers", admin.CreateCustomer)
	protected.Put("/customers/{id}", admin.UpdateCustomer)
	protected.Delete("/customers/{id}", admin.DeleteCustomer)

	// Finance & Accounting (admin & finance roles)
	finance := protected.Middleware(requireRole("admin", "finance"))
	finance.Get("/invoices", admin.ListInvoices)
	finance.Post("/invoices", admin.CreateInvoice)
	finance.Get("/invoices/{id}", admin.GetInvoice)
	finance.Get("/invoices/{id}/pdf", admin.InvoicePDF)
	finance.Post("/invoices/{id}/payments", admin.RecordInvoicePayment)
	finance.Post("/invoices/{id}/void", admin.VoidInvoice)

	finance.Get("/expenses", admin.ListExpenses)
	finance.Post("/expenses", admin.CreateExpense)
	finance.Put("/expenses/{id}", admin.UpdateExpense)
	finance.Delete("/expenses/{id}", admin.DeleteExpense)
	finance.Get("/payments", admin.ListPayments)

	finance.Get("/finance/report", admin.GetFinanceReport)
	finance.Get("/finance/pdf", admin.FinanceReportPDF)
	finance.Get("/finance/export", admin.ExportFinanceCSV)

	// Admin-only master configuration & user management
	adminOnly := protected.Middleware(requireRole("admin"))
	adminOnly.Post("/pools", admin.CreatePool)
	adminOnly.Put("/pools/{id}", admin.UpdatePool)
	adminOnly.Delete("/pools/{id}", admin.DeletePool)
	adminOnly.Post("/fleet-classes", admin.CreateFleetClass)
	adminOnly.Put("/fleet-classes/{id}", admin.UpdateFleetClass)
	adminOnly.Post("/vehicles", admin.CreateVehicle)
	adminOnly.Put("/vehicles/{id}", admin.UpdateVehicle)
	adminOnly.Delete("/vehicles/{id}", admin.DeleteVehicle)
	adminOnly.Post("/drivers", admin.CreateDriver)
	adminOnly.Put("/drivers/{id}", admin.UpdateDriver)
	adminOnly.Delete("/drivers/{id}", admin.DeleteDriver)
	adminOnly.Post("/routes", admin.CreateRoute)
	adminOnly.Put("/routes/{id}", admin.UpdateRoute)
	adminOnly.Delete("/routes/{id}", admin.DeleteRoute)
	adminOnly.Get("/users", admin.ListUsers)
	adminOnly.Post("/users", admin.CreateUser)
	adminOnly.Put("/users/{id}", admin.UpdateUser)
	adminOnly.Delete("/users/{id}", admin.DeleteUser)
	adminOnly.Put("/settings", admin.UpdateSettings)
	adminOnly.Post("/settings/logo", admin.UploadBrandLogo)
	adminOnly.Delete("/settings/logo", admin.DeleteBrandLogo)
}
