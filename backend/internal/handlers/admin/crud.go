package admin

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"sevinde/internal/auth"
	authh "sevinde/internal/handlers/auth"
	"sevinde/internal/handlers/categories"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
)

// reservedParams are list query parameters that are not column filters.
var reservedParams = map[string]bool{
	"page": true, "per_page": true, "q": true, "sort": true, "order": true,
	"include_deleted": true, "only_deleted": true, "created_from": true, "created_to": true,
}

// MinPasswordLength mirrors /auth/register.
const MinPasswordLength = 8

// ---- list -------------------------------------------------------------------

func (h *handler) list(c *gin.Context, t *Table) {
	page, perPage := httpx.Paginate(c)
	q := h.db(c).Model(t.New())

	if t.SoftDelete {
		if b, _ := parseBool(c.Query("only_deleted")); b {
			q = q.Unscoped().Where("deleted_at IS NOT NULL")
		} else if b, _ := parseBool(c.Query("include_deleted")); b {
			q = q.Unscoped()
		}
	}

	if s := strings.TrimSpace(c.Query("q")); s != "" {
		var conds []string
		var args []any
		like := "%" + strings.ToLower(s) + "%"
		for _, col := range t.Searchable {
			conds = append(conds, fmt.Sprintf("LOWER(%s) LIKE ?", col))
			args = append(args, like)
		}
		if n, err := strconv.ParseUint(s, 10, 64); err == nil {
			conds = append(conds, "id = ?")
			args = append(args, n)
		}
		if len(conds) == 0 {
			q = q.Where("1 = 0")
		} else {
			q = q.Where("("+strings.Join(conds, " OR ")+")", args...)
		}
	}

	errs := map[string]string{}
	keys := make([]string, 0, len(c.Request.URL.Query()))
	for k := range c.Request.URL.Query() {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if reservedParams[k] {
			continue
		}
		col := t.Col(k)
		if col == nil || col.index == nil {
			continue // unknown parameters are ignored
		}
		if !col.Filterable {
			errs[k] = "Câmpul nu poate fi filtrat"
			continue
		}
		val, isNull, ok := filterValue(col, c.Query(k))
		if !ok {
			errs[k] = "Valoare invalidă pentru filtru"
			continue
		}
		if isNull {
			q = q.Where(clause.Eq{Column: clause.Column{Name: col.Name}, Value: nil})
		} else if t.Name == "listings" && col.Name == "category_id" {
			// A category filter includes every subcategory.
			ids, err := categories.DescendantIDs(h.db(c), uintValue(val))
			if err != nil {
				httpx.Internal(c, err)
				return
			}
			q = q.Where("category_id IN ?", ids)
		} else {
			q = q.Where(clause.Eq{Column: clause.Column{Name: col.Name}, Value: val})
		}
	}
	if s := c.Query("created_from"); s != "" {
		if tm, ok := parseTime(s); ok {
			q = q.Where("created_at >= ?", tm)
		} else {
			errs["created_from"] = "Dată invalidă"
		}
	}
	if s := c.Query("created_to"); s != "" {
		if tm, ok := parseTime(s); ok {
			if len(strings.TrimSpace(s)) == len("2006-01-02") {
				q = q.Where("created_at < ?", tm.Add(24*time.Hour)) // whole day inclusive
			} else {
				q = q.Where("created_at <= ?", tm)
			}
		} else {
			errs["created_to"] = "Dată invalidă"
		}
	}

	sortCol := c.DefaultQuery("sort", "id")
	if col := t.Col(sortCol); col == nil || col.index == nil {
		errs["sort"] = "Coloană de sortare invalidă"
	}
	order := strings.ToLower(c.DefaultQuery("order", "desc"))
	if order != "asc" && order != "desc" {
		errs["order"] = "Ordine invalidă (asc|desc)"
	}
	if len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}

	q = q.Session(&gorm.Session{})
	var total int64
	if err := q.Count(&total).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	slice := t.NewSlice()
	orderBy := clause.OrderBy{Columns: []clause.OrderByColumn{{Column: clause.Column{Name: sortCol}, Desc: order == "desc"}}}
	if sortCol != "id" {
		orderBy.Columns = append(orderBy.Columns, clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true})
	}
	if err := q.Clauses(orderBy).Offset(httpx.Offset(page, perPage)).Limit(perPage).Find(slice).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, httpx.Paged(h.rows(c, t, slice), total, page, perPage))
}

// rows converts a pointer to a model slice into enriched JSON rows.
func (h *handler) rows(c *gin.Context, t *Table, slice any) []map[string]any {
	ms := sliceModels(slice)
	rows := make([]map[string]any, 0, len(ms))
	for _, m := range ms {
		rows = append(rows, t.rowMap(m))
	}
	h.enrich(h.db(c), t, rows)
	return rows
}

// ---- get --------------------------------------------------------------------

func (h *handler) get(c *gin.Context, t *Table) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	if m := h.load(c, t, id, true); m != nil {
		h.respondRow(c, t, m, http.StatusOK)
	}
}

// ---- create / patch ---------------------------------------------------------

// readBody decodes the JSON object body (422 on failure).
func readBody(c *gin.Context) (map[string]any, bool) {
	var body map[string]any
	dec := json.NewDecoder(c.Request.Body)
	if err := dec.Decode(&body); err != nil || body == nil {
		httpx.ValidationError(c, map[string]string{"body": "Corpul cererii trebuie să fie un obiect JSON"})
		return nil, false
	}
	return body, true
}

// collect validates and converts the editable columns present in body.
// Unknown and read-only keys are ignored.
func collect(t *Table, body map[string]any, create bool) (map[string]any, map[string]string) {
	vals := map[string]any{}
	errs := map[string]string{}
	for k, raw := range body {
		col := t.Col(k)
		if col == nil || !col.Editable || col.index == nil {
			continue
		}
		v, msg := coerce(col, raw)
		if msg != "" {
			errs[k] = msg
			continue
		}
		if s, ok := v.(string); ok && col.Required && strings.TrimSpace(s) == "" {
			errs[k] = "Câmp obligatoriu"
			continue
		}
		vals[k] = v
	}
	if create {
		for _, col := range t.Columns {
			if !col.Required || col.index == nil {
				continue
			}
			if _, ok := vals[col.Name]; !ok {
				if _, bad := errs[col.Name]; !bad {
					errs[col.Name] = "Câmp obligatoriu"
				}
			}
		}
	}
	return vals, errs
}

// prepare applies table-specific rules. extra holds values set outside the
// JSON (e.g. password_hash). It returns field errors.
func (h *handler) prepare(c *gin.Context, t *Table, body, vals map[string]any, create bool, id uint) (extra map[string]any, errs map[string]string) {
	extra = map[string]any{}
	errs = map[string]string{}
	switch t.Name {
	case "users":
		if v, ok := vals["email"].(string); ok {
			email := authh.NormalizeEmail(v)
			if !authh.ValidEmail(email) {
				errs["email"] = "Adresă de email invalidă"
			}
			vals["email"] = email
		}
		pw, has := body["password"]
		if has && pw != nil && pw != "" {
			s, ok := pw.(string)
			switch {
			case !ok:
				errs["password"] = "Trebuie să fie text"
			case len([]rune(s)) < MinPasswordLength:
				errs["password"] = fmt.Sprintf("Minim %d caractere", MinPasswordLength)
			default:
				hash, err := auth.HashPassword(s)
				if err != nil {
					errs["password"] = "Parola nu a putut fi procesată"
				} else {
					extra["password_hash"] = hash
				}
			}
		} else if create {
			errs["password"] = "Câmp obligatoriu"
		}
		if !create && id == auth.UserID(c) {
			if r, ok := vals["role"]; ok && r != models.RoleAdmin {
				errs["role"] = "Nu îți poți retrage singur rolul de administrator"
			}
			if s, ok := vals["status"]; ok && s == models.UserStatusBanned {
				errs["status"] = "Nu te poți bloca singur"
			}
		}
	case "listings":
		if create {
			if r, _ := vals["ref"].(string); strings.TrimSpace(r) == "" {
				extra["ref"] = h.newListingRef(c)
				delete(vals, "ref")
			}
			if vals["status"] == models.ListingStatusActive {
				now := time.Now().UTC()
				if _, ok := vals["published_at"]; !ok {
					vals["published_at"] = now
				}
				if _, ok := vals["expires_at"]; !ok {
					vals["expires_at"] = now.Add(models.ListingLifetime)
				}
			}
		}
	case "categories":
		if v, ok := vals["slug"].(string); ok {
			vals["slug"] = strings.ToLower(strings.TrimSpace(v))
		}
		if p, ok := vals["parent_id"].(int64); ok && !create && uint(p) == id {
			errs["parent_id"] = "O categorie nu poate fi propriul părinte"
		}
	case "pages":
		if v, ok := vals["slug"].(string); ok {
			slug := strings.ToLower(strings.TrimSpace(v))
			vals["slug"] = slug
			if !validSlug(slug) {
				errs["slug"] = "Slug invalid (doar litere mici, cifre și cratimă)"
			}
		}
	case "offers":
		if _, ok := vals["expires_at"]; create && !ok {
			vals["expires_at"] = time.Now().UTC().Add(models.OfferLifetime)
		}
	case "refresh_tokens", "password_resets":
		if create {
			extra["token_hash"] = auth.HashToken(auth.RandomToken(32))
			if _, ok := vals["expires_at"]; !ok {
				vals["expires_at"] = time.Now().UTC().Add(30 * 24 * time.Hour)
			}
		}
	}
	return extra, errs
}

func (h *handler) newListingRef(c *gin.Context) string {
	for i := 0; i < 20; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(9000000))
		if err != nil {
			break
		}
		ref := fmt.Sprintf("SV-%d", 1000000+n.Int64())
		var cnt int64
		h.db(c).Unscoped().Model(&models.Listing{}).Where("ref = ?", ref).Count(&cnt)
		if cnt == 0 {
			return ref
		}
	}
	return fmt.Sprintf("SV-%d", time.Now().UnixNano()%1e10)
}

func (h *handler) create(c *gin.Context, t *Table) {
	body, ok := readBody(c)
	if !ok {
		return
	}
	vals, errs := collect(t, body, true)
	extra, perrs := h.prepare(c, t, body, vals, true, 0)
	for k, v := range perrs {
		errs[k] = v
	}
	if len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}

	// JSON -> struct (as the public handlers do), then the extra values.
	buf, err := json.Marshal(vals)
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	m := t.New()
	if err := json.Unmarshal(buf, m); err != nil {
		httpx.ValidationError(c, map[string]string{"body": "Date invalide: " + err.Error()})
		return
	}
	setExtra(m, extra)

	db := h.db(c)
	if err := db.Omit(clause.Associations).Create(m).Error; err != nil {
		dbError(c, err)
		return
	}
	// GORM skips zero values of columns with a DB default (e.g. is_active=false
	// would become true): write the explicitly provided ones again.
	fix := map[string]any{}
	for k, v := range vals {
		if col := t.Col(k); col != nil && col.hasDefault {
			fix[k] = v
		}
	}
	if len(fix) > 0 {
		if err := db.Model(m).UpdateColumns(fix).Error; err != nil {
			dbError(c, err)
			return
		}
	}
	if fresh := h.load(c, t, modelID(m), true); fresh != nil {
		h.respondRow(c, t, fresh, http.StatusCreated)
	}
}

// setExtra assigns values to struct fields by column name (fields hidden from
// JSON such as password_hash, or read-only ones such as token_hash).
func setExtra(m any, extra map[string]any) {
	for k, v := range extra {
		switch mm := m.(type) {
		case *models.User:
			if k == "password_hash" {
				mm.PasswordHash = v.(string)
			}
		case *models.Listing:
			if k == "ref" {
				mm.Ref = v.(string)
			}
		case *models.RefreshToken:
			if k == "token_hash" {
				mm.TokenHash = v.(string)
			}
		case *models.PasswordReset:
			if k == "token_hash" {
				mm.TokenHash = v.(string)
			}
		}
	}
}

func (h *handler) patch(c *gin.Context, t *Table) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	m := h.load(c, t, id, false)
	if m == nil {
		return
	}
	body, ok := readBody(c)
	if !ok {
		return
	}
	vals, errs := collect(t, body, false)
	extra, perrs := h.prepare(c, t, body, vals, false, id)
	for k, v := range perrs {
		errs[k] = v
	}
	if len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}
	for k, v := range extra {
		vals[k] = v
	}
	if len(vals) == 0 {
		httpx.ValidationError(c, map[string]string{"body": "Niciun câmp editabil în cerere"})
		return
	}
	if err := h.db(c).Unscoped().Model(m).Omit(clause.Associations).Updates(vals).Error; err != nil {
		dbError(c, err)
		return
	}
	if t.Name == "users" && vals["status"] == models.UserStatusBanned {
		_ = auth.RevokeAllRefreshTokens(h.db(c), id)
	}
	if fresh := h.load(c, t, id, true); fresh != nil {
		h.respondRow(c, t, fresh, http.StatusOK)
	}
}

// ---- delete / restore -------------------------------------------------------

func (h *handler) remove(c *gin.Context, t *Table) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	if t.Name == "users" && id == auth.UserID(c) {
		httpx.ValidationError(c, map[string]string{"id": "Nu îți poți șterge propriul cont din administrare"})
		return
	}
	m := h.load(c, t, id, false)
	if m == nil {
		return
	}
	hard, _ := parseBool(c.Query("hard"))
	db := h.db(c)
	if hard || !t.SoftDelete {
		db = db.Unscoped()
		hard = true
	}
	if err := db.Delete(m).Error; err != nil {
		dbError(c, err)
		return
	}
	if t.Name == "users" {
		_ = auth.RevokeAllRefreshTokens(h.db(c), id)
	}
	httpx.OK(c, http.StatusOK, gin.H{"deleted": true, "hard": hard, "id": id})
}

func (h *handler) restore(c *gin.Context, t *Table) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	m := h.load(c, t, id, false)
	if m == nil {
		return
	}
	if err := h.db(c).Unscoped().Model(m).Update("deleted_at", nil).Error; err != nil {
		dbError(c, err)
		return
	}
	if fresh := h.load(c, t, id, true); fresh != nil {
		h.respondRow(c, t, fresh, http.StatusOK)
	}
}

// uintValue converts an int filter value to uint (0 for negatives / other types).
func uintValue(v any) uint {
	if n, ok := v.(int64); ok && n > 0 {
		return uint(n)
	}
	return 0
}

// validSlug reports whether s is a non-empty [a-z0-9-] slug.
func validSlug(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}
