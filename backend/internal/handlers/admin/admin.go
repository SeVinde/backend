// Package admin implements the administration API (docs/SPEC.md §3.2):
// GET /admin/schema, a generic CRUD manager for every table of the registry,
// table actions (ban, approve, resolve, ...) and dashboard statistics.
// Every route requires an authenticated admin.
package admin

import (
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/auth"
	"sevinde/internal/httpx"
)

// Register mounts /admin/* (RequireAuth + RequireAdmin).
func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{deps: deps}
	g := api.Group("/admin", auth.RequireAuth(deps.DB), auth.RequireAdmin())

	g.GET("/schema", h.schema)
	g.GET("/stats/overview", h.statsOverview)
	g.GET("/stats/timeseries", h.statsTimeseries)

	// Actions (registered before the generic routes for readability; the
	// paths do not overlap).
	g.POST("/users/:id/ban", h.userBan)
	g.POST("/users/:id/unban", h.userUnban)
	g.POST("/users/:id/make-admin", h.userMakeAdmin)
	g.POST("/listings/:id/approve", h.listingApprove)
	g.POST("/listings/:id/remove", h.listingRemove)
	g.POST("/listings/:id/promote", h.listingPromote)
	g.POST("/listings/:id/images", h.listingImagesUpload)
	g.PUT("/listings/:id/images/order", h.listingImagesOrder)
	g.DELETE("/listings/:id/images/:imageId", h.listingImagesDelete)
	g.POST("/reports/:id/resolve", h.reportResolve)
	g.POST("/reports/:id/dismiss", h.reportDismiss)

	for _, t := range Tables() {
		t := t
		base := "/" + t.Name
		g.GET(base, h.withTable(t, h.list))
		g.POST(base, h.withTable(t, h.create))
		g.GET(base+"/:id", h.withTable(t, h.get))
		g.PATCH(base+"/:id", h.withTable(t, h.patch))
		g.DELETE(base+"/:id", h.withTable(t, h.remove))
		if t.SoftDelete {
			g.POST(base+"/:id/restore", h.withTable(t, h.restore))
		}
	}
}

type handler struct {
	deps app.Deps
}

func (h *handler) db(c *gin.Context) *gorm.DB { return h.deps.DB.WithContext(c.Request.Context()) }

func (h *handler) withTable(t *Table, fn func(*gin.Context, *Table)) gin.HandlerFunc {
	return func(c *gin.Context) { fn(c, t) }
}

// ---- schema -------------------------------------------------------------------

type tableSchema struct {
	Name       string    `json:"name"`
	Label      string    `json:"label"`
	PrimaryKey string    `json:"primary_key"`
	LabelField string    `json:"label_field"`
	Columns    []*Column `json:"columns"`
	Searchable []string  `json:"searchable"`
	Filterable []string  `json:"filterable"`
	SoftDelete bool      `json:"soft_delete"`
	Actions    []Action  `json:"actions"`
	Extra      []string  `json:"extra_fields"`
}

func (h *handler) schema(c *gin.Context) {
	tables := gin.H{}
	order := make([]string, 0, len(tableOrder))
	for _, t := range Tables() {
		var filterable []string
		for _, col := range t.Columns {
			if col.Filterable && col.index != nil {
				filterable = append(filterable, col.Name)
			}
		}
		actions := t.Actions
		if actions == nil {
			actions = []Action{}
		}
		tables[t.Name] = tableSchema{
			Name: t.Name, Label: t.Label, PrimaryKey: "id", LabelField: t.LabelField,
			Columns: t.Columns, Searchable: nonNilStrings(t.Searchable), Filterable: nonNilStrings(filterable),
			SoftDelete: t.SoftDelete, Actions: actions, Extra: extraFields(t),
		}
		order = append(order, t.Name)
	}
	httpx.OK(c, http.StatusOK, gin.H{"tables": tables, "order": order})
}

// extraFields lists the derived (read-only) keys added to the rows of t.
func extraFields(t *Table) []string {
	out := []string{}
	for _, col := range t.Columns {
		if col.Relation != nil && col.Relation.DisplayKey != "" {
			out = append(out, col.Relation.DisplayKey)
		}
	}
	switch t.Name {
	case "listings":
		out = append(out, "cover_url")
	case "users":
		out = append(out, "listings_count")
	}
	return out
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// ---- shared helpers -------------------------------------------------------------

// load fetches row id of t (soft-deleted rows included). It writes 404 and
// returns nil when missing.
func (h *handler) load(c *gin.Context, t *Table, id uint, preload bool) any {
	m := t.New()
	q := h.db(c).Unscoped()
	if preload {
		for _, p := range t.Preloads {
			q = q.Preload(p)
		}
	}
	if err := q.First(m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.NotFound(c, "")
		} else {
			httpx.Internal(c, err)
		}
		return nil
	}
	return m
}

// respondRow writes a single enriched row (with preloaded relations).
func (h *handler) respondRow(c *gin.Context, t *Table, m any, status int) {
	row := t.rowMap(m)
	h.enrich(h.db(c), t, []map[string]any{row})
	v := reflect.Indirect(reflect.ValueOf(m))
	for _, p := range t.Preloads {
		f := v.FieldByName(p)
		sf, ok := v.Type().FieldByName(p)
		if !f.IsValid() || !ok {
			continue
		}
		key := strings.SplitN(sf.Tag.Get("json"), ",", 2)[0]
		if key == "" || key == "-" {
			key = strings.ToLower(p)
		}
		row[key] = relationValue(f)
	}
	httpx.OK(c, status, row)
}

// relationValue renders a preloaded relation with the registry columns of
// its table when known (falls back to the raw value).
func relationValue(f reflect.Value) any {
	switch f.Kind() {
	case reflect.Slice:
		out := make([]any, 0, f.Len())
		for i := 0; i < f.Len(); i++ {
			out = append(out, relationValue(f.Index(i)))
		}
		return out
	case reflect.Pointer:
		if f.IsNil() {
			return nil
		}
		return relationValue(f.Elem())
	case reflect.Struct:
		for _, t := range registry {
			if t.modelType == f.Type() {
				return t.rowMap(f.Addr().Interface())
			}
		}
	}
	return f.Interface()
}

// dbError maps constraint violations to 409 and the rest to 500.
func dbError(c *gin.Context, err error) {
	msg := strings.ToLower(err.Error())
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate key"):
		httpx.Conflict(c, "Există deja o înregistrare cu aceste valori unice")
	case errors.Is(err, gorm.ErrForeignKeyViolated) || strings.Contains(msg, "foreign key"):
		httpx.Conflict(c, "Operația încalcă o relație (referință inexistentă sau înregistrare folosită de alte date)")
	default:
		httpx.Internal(c, err)
	}
}
