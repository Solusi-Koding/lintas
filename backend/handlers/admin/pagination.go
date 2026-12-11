package admin

import (
	"math"
	"strconv"

	"go.laravel.com/web"
)

type PageParams struct {
	Page    int
	PerPage int
	Offset  int
}

type PageMeta struct {
	Page     int   `json:"page"`
	PerPage  int   `json:"per_page"`
	Total    int64 `json:"total"`
	LastPage int   `json:"last_page"`
}

func parsePage(r *web.Request, defaultPerPage int) PageParams {
	qs := r.URL.Query()
	page, err := strconv.Atoi(qs.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	perPage, err := strconv.Atoi(qs.Get("per_page"))
	if err != nil || perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > 200 {
		perPage = 200
	}
	return PageParams{
		Page:    page,
		PerPage: perPage,
		Offset:  (page - 1) * perPage,
	}
}

func buildMeta(p PageParams, total int64) PageMeta {
	last := int(math.Ceil(float64(total) / float64(p.PerPage)))
	if last < 1 {
		last = 1
	}
	return PageMeta{
		Page:     p.Page,
		PerPage:  p.PerPage,
		Total:    total,
		LastPage: last,
	}
}
