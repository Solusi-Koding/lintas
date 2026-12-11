package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLogoURLToCompanySettings(ctx context.Context) error {
	hasCol, err := schema.HasColumn(ctx, "company_settings", "logo_url")
	if err != nil || hasCol {
		return err
	}
	return schema.Alter(ctx, "company_settings", func(table *schema.Blueprint) {
		table.String("logo_url").Default("")
	})
}
