package admin

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"lintas/models"
)

type UserRow struct {
	ID        int64     `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	Email     string    `db:"email" json:"email"`
	Role      string    `db:"role" json:"role"`
	PoolID    *int64    `db:"pool_id" json:"pool_id"`
	PoolName  string    `db:"pool_name" json:"pool_name"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

func ListUsers(r *web.Request) *web.Response {
	p := parsePage(r, 15)
	where := "WHERE 1=1"
	args := []any{}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (u.name LIKE ? OR u.email LIKE ?)"
		args = append(args, like, like)
	}
	if role := strings.TrimSpace(r.URL.Query().Get("role")); role != "" {
		where += " AND u.role = ?"
		args = append(args, role)
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, "SELECT COUNT(*) AS total FROM users u "+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	queryArgs := append(append([]any{}, args...), p.PerPage, p.Offset)
	users, err := db.Select[UserRow](r, `
		SELECT u.id, u.name, u.email, u.role, u.pool_id, COALESCE(p.name, 'Kantor Pusat') AS pool_name, u.created_at
		FROM users u
		LEFT JOIN pools p ON p.id = u.pool_id
		`+where+`
		ORDER BY u.id ASC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"users": users,
		"meta":  buildMeta(p, cnt.Total),
	})
}

type CreateUserForm struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	PoolID   *int64 `json:"pool_id"`
	Password string `json:"password"`
}

func (f *CreateUserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(150)),
		rule.Field(&f.Role, rule.Required, rule.In("admin", "finance", "operator")),
		rule.Field(&f.Password, rule.Required, rule.Min(6), rule.Max(72)),
	)
}

func CreateUser(r *web.Request) *web.Response {
	form, err := r.Validate[CreateUserForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.PoolID != nil && *form.PoolID <= 0 {
		form.PoolID = nil
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	id, err := db.Table("users").InsertGetID(r, db.Values{
		"name":       form.Name,
		"email":      strings.ToLower(strings.TrimSpace(form.Email)),
		"role":       form.Role,
		"pool_id":    form.PoolID,
		"password":   hashed,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "Email sudah terdaftar.")
		}
		return web.Fail(err)
	}
	user, err := db.Table("users").Find[models.User](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"user": user})
}

type UpdateUserForm struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	PoolID   *int64 `json:"pool_id"`
	Password string `json:"password"`
}

func (f *UpdateUserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(150)),
		rule.Field(&f.Role, rule.Required, rule.In("admin", "finance", "operator")),
		rule.Field(&f.Password, rule.Max(72)),
	)
}

func UpdateUser(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[UpdateUserForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.PoolID != nil && *form.PoolID <= 0 {
		form.PoolID = nil
	}
	vals := db.Values{
		"name":       form.Name,
		"email":      strings.ToLower(strings.TrimSpace(form.Email)),
		"role":       form.Role,
		"pool_id":    form.PoolID,
		"updated_at": time.Now(),
	}
	if strings.TrimSpace(form.Password) != "" {
		if len(form.Password) < 6 {
			return web.Invalid("password", "Kata sandi minimal 6 karakter.")
		}
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		vals["password"] = hashed
	}
	if _, err := db.Table("users").Where("id", "=", id).Update(r, vals); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "Email sudah digunakan pengguna lain.")
		}
		return web.Fail(err)
	}
	user, err := db.Table("users").Find[models.User](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"user": user})
}

func DeleteUser(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	cur := models.CurrentUser(r)
	if cur != nil && cur.ID == id {
		return web.Invalid("user", "Tidak dapat menghapus akun yang sedang login.")
	}
	if _, err := db.Table("users").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
