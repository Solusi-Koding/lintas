package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLogoInDocsToCompanySettings(ctx context.Context) error {
	hasCol, err := schema.HasColumn(ctx, "company_settings", "logo_in_docs")
	if err != nil || hasCol {
		return err
	}
	return schema.Alter(ctx, "company_settings", func(table *schema.Blueprint) {
		table.Boolean("logo_in_docs").Default(true)
	})
}
