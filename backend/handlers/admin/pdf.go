package admin

import (
	"bytes"
	"fmt"
	"io"

	"go.laravel.com/web"
)

func pdfResponse(filename string, data []byte, download bool) *web.Response {
	disp := "inline"
	if download {
		disp = "attachment"
	}
	return web.Stream(func(w io.Writer) error {
		_, err := bytes.NewReader(data).WriteTo(w)
		return err
	}).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disp, filename)).
		WithHeader("Cache-Control", "no-store")
}
