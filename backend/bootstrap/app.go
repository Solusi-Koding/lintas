package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"

	"lintas/commands"
	"lintas/database/migrations"
	"lintas/database/schema"
	"lintas/database/seeders"
	"lintas/jobs"
	"lintas/listeners"
	"lintas/models"
	"lintas/routes"
	"lintas/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			API:    routes.API,
			Bare:   routes.Bare,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Share session + cookie encryption with /api so the Svelte SPA authenticates with HttpOnly session cookies.
			for _, mw := range m.Web {
				switch mw.(type) {
				case middleware.EncryptCookies, *middleware.EncryptCookies,
					middleware.StartSession, *middleware.StartSession:
					m.API.Append(mw)
				}
			}
			m.API.Append(auth.Session[models.User]{})
		},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}
