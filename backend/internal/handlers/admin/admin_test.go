package admin_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

type env struct {
	r          *gin.Engine
	deps       app.Deps
	db         *gorm.DB
	adminTok   string
	admin      models.User
	userTok    string
	user       models.User
	root, leaf models.Category
}

func setup(t *testing.T) *env {
	t.Helper()
	r, deps := testutil.NewTestServer(t)
	e := &env{r: r, deps: deps, db: deps.DB}
	e.adminTok, e.admin = testutil.RegisterAndLogin(t, r, "admin@example.com")
	testutil.MakeAdmin(t, deps.DB, e.admin.ID)
	e.userTok, e.user = testutil.RegisterAndLogin(t, r, "ioana@example.com")
	e.root = models.Category{Name: "Electronice", Slug: "electronice", IsActive: true}
	must(t, e.db.Create(&e.root).Error)
	e.leaf = models.Category{Name: "Telefoane", Slug: "telefoane", ParentID: &e.root.ID, IsActive: true}
	must(t, e.db.Create(&e.leaf).Error)
	return e
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

var refN int

func (e *env) listing(t *testing.T, title, status string, price float64, catID uint) models.Listing {
	t.Helper()
	refN++
	l := models.Listing{
		UserID: e.user.ID, CategoryID: catID, Title: title, Description: "Descriere suficient de lungă pentru test",
		Price: price, Currency: "RON", Condition: models.ConditionUsed, Status: status, City: "Cluj-Napoca",
		Ref: fmt.Sprintf("SV-T%05d", refN),
	}
	must(t, e.db.Create(&l).Error)
	return l
}

func (e *env) do(t *testing.T, method, path string, body any) (int, map[string]any) {
	t.Helper()
	w := testutil.DoJSON(t, e.r, method, "/api/v1/admin"+path, body, e.adminTok)
	if w.Body.Len() == 0 {
		return w.Code, nil
	}
	return w.Code, testutil.Decode(t, w)
}

func expect(t *testing.T, code, want int, body map[string]any) {
	t.Helper()
	if code != want {
		t.Fatalf("status %d, want %d: %v", code, want, body)
	}
}

func items(t *testing.T, body map[string]any) []map[string]any {
	t.Helper()
	raw, ok := body["items"].([]any)
	if !ok {
		t.Fatalf("no items in %v", body)
	}
	out := make([]map[string]any, len(raw))
	for i, it := range raw {
		out[i] = it.(map[string]any)
	}
	return out
}

func fieldErr(t *testing.T, body map[string]any, field string) {
	t.Helper()
	e, _ := body["error"].(map[string]any)
	fields, _ := e["fields"].(map[string]any)
	if _, ok := fields[field]; !ok {
		t.Fatalf("expected field error %q in %v", field, body)
	}
}

func TestPermissions(t *testing.T) {
	e := setup(t)
	paths := []struct{ method, path string }{
		{"GET", "/schema"}, {"GET", "/stats/overview"}, {"GET", "/stats/timeseries"},
		{"GET", "/users"}, {"GET", "/listings/1"}, {"POST", "/categories"}, {"PATCH", "/users/1"},
		{"DELETE", "/categories/1"}, {"POST", "/users/1/ban"}, {"POST", "/listings/1/approve"},
		{"POST", "/reports/1/resolve"}, {"GET", "/refresh_tokens"}, {"GET", "/password_resets"},
	}
	for _, p := range paths {
		w := testutil.DoJSON(t, e.r, p.method, "/api/v1/admin"+p.path, map[string]any{}, e.userTok)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s %s as user: %d %s", p.method, p.path, w.Code, w.Body.String())
		}
		w = testutil.DoJSON(t, e.r, p.method, "/api/v1/admin"+p.path, nil, "")
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s anonymous: %d", p.method, p.path, w.Code)
		}
	}
}

func TestSchema(t *testing.T) {
	e := setup(t)
	code, body := e.do(t, "GET", "/schema", nil)
	expect(t, code, 200, body)
	tables := body["tables"].(map[string]any)
	want := []string{"users", "listings", "categories", "listing_images", "listing_specs", "favorites", "saved_searches",
		"conversations", "messages", "offers", "reviews", "reports", "transactions", "notifications", "pages", "refresh_tokens", "password_resets"}
	if len(tables) != len(want) || len(body["order"].([]any)) != len(want) {
		t.Fatalf("tables: %d", len(tables))
	}
	col := func(table, name string) map[string]any {
		tb := tables[table].(map[string]any)
		for _, c := range tb["columns"].([]any) {
			if cm := c.(map[string]any); cm["name"] == name {
				return cm
			}
		}
		return nil
	}
	for _, name := range want {
		if tables[name] == nil {
			t.Fatalf("missing %s", name)
		}
	}
	users := tables["users"].(map[string]any)
	if users["label"] != "Utilizatori" || users["soft_delete"] != true || len(users["actions"].([]any)) != 4 {
		t.Fatalf("users schema: %v", users)
	}
	if col("users", "password_hash") != nil {
		t.Fatal("password_hash exposed")
	}
	if pw := col("users", "password"); pw == nil || pw["write_only"] != true || pw["editable"] != true {
		t.Fatalf("password column: %v", pw)
	}
	if em := col("users", "email"); em["type"] != "string" || em["required"] != true || em["editable"] != true {
		t.Fatalf("email column: %v", em)
	}
	if id := col("users", "id"); id["editable"] != false || id["type"] != "int" {
		t.Fatalf("id column: %v", id)
	}
	st := col("listings", "status")
	if st["type"] != "enum" || len(st["enum"].([]any)) != len(models.ListingStatuses) {
		t.Fatalf("listing status: %v", st)
	}
	rel := col("listings", "user_id")["relation"].(map[string]any)
	if rel["table"] != "users" || rel["label_field"] != "name" || rel["display_key"] != "user_name" {
		t.Fatalf("relation: %v", rel)
	}
	if d := col("listings", "description"); d["type"] != "text" {
		t.Fatalf("description: %v", d)
	}
	if d := col("listings", "published_at"); d["type"] != "datetime" || d["nullable"] != true {
		t.Fatalf("published_at: %v", d)
	}
	if d := col("listings", "price"); d["type"] != "float" {
		t.Fatalf("price: %v", d)
	}
	if d := col("categories", "is_active"); d["type"] != "bool" || d["required"] != false {
		t.Fatalf("is_active: %v", d)
	}
	if d := col("notifications", "data"); d["type"] != "json" {
		t.Fatalf("data: %v", d)
	}
	if d := col("refresh_tokens", "token_hash"); d["editable"] != false {
		t.Fatalf("token_hash: %v", d)
	}
	if d := col("reviews", "rating"); d["min"] != 1.0 || d["max"] != 5.0 {
		t.Fatalf("rating: %v", d)
	}
	if tables["listings"].(map[string]any)["searchable"].([]any)[0] != "title" {
		t.Fatal("searchable")
	}

	// Every exposed (non-virtual) column exists in the database.
	for name, tb := range tables {
		for _, c := range tb.(map[string]any)["columns"].([]any) {
			cm := c.(map[string]any)
			if cm["write_only"] == true {
				continue
			}
			if !e.db.Migrator().HasColumn(name, cm["name"].(string)) {
				t.Errorf("%s.%s is not a DB column", name, cm["name"])
			}
		}
	}
}

func TestListFiltersPaginationSearch(t *testing.T) {
	e := setup(t)
	a := e.listing(t, "Telefon Samsung Galaxy S21 impecabil", models.ListingStatusActive, 1500, e.leaf.ID)
	e.listing(t, "Laptop Lenovo ThinkPad T480 i5", models.ListingStatusActive, 2200, e.root.ID)
	e.listing(t, "Bicicletă Pegas Strada 1 retro", models.ListingStatusPending, 800, e.root.ID)
	del := e.listing(t, "Anunț șters care nu apare implicit", models.ListingStatusActive, 10, e.root.ID)
	must(t, e.db.Delete(&del).Error)
	must(t, e.db.Create(&models.ListingImage{ListingID: a.ID, URL: "/uploads/a2.jpg", SortOrder: 2}).Error)
	must(t, e.db.Create(&models.ListingImage{ListingID: a.ID, URL: "/uploads/a1.jpg", SortOrder: 1}).Error)

	code, body := e.do(t, "GET", "/listings", nil)
	expect(t, code, 200, body)
	if body["total"] != 3.0 {
		t.Fatalf("total %v", body["total"])
	}
	code, body = e.do(t, "GET", "/listings?include_deleted=1", nil)
	expect(t, code, 200, body)
	if body["total"] != 4.0 {
		t.Fatalf("include_deleted total %v", body["total"])
	}
	code, body = e.do(t, "GET", "/listings?only_deleted=1", nil)
	if body["total"] != 1.0 || items(t, body)[0]["deleted_at"] == nil {
		t.Fatalf("only_deleted %v", body)
	}

	code, body = e.do(t, "GET", "/listings?status=active&sort=price&order=asc", nil)
	expect(t, code, 200, body)
	rows := items(t, body)
	if len(rows) != 2 || rows[0]["id"] != float64(a.ID) {
		t.Fatalf("filter/sort: %v", rows)
	}
	r0 := rows[0]
	if r0["cover_url"] != testutil.TestBaseURL+"/uploads/a1.jpg" || r0["category_name"] != "Telefoane" || r0["user_name"] != e.user.Name {
		t.Fatalf("enrichment: %v", r0)
	}
	if _, ok := r0["user"]; ok {
		t.Fatal("relation struct leaked into row")
	}

	code, body = e.do(t, "GET", "/listings?per_page=2&page=2&sort=id&order=asc", nil)
	expect(t, code, 200, body)
	if rows := items(t, body); len(rows) != 1 || body["page"] != 2.0 || body["per_page"] != 2.0 || body["total"] != 3.0 {
		t.Fatalf("pagination: %v", body)
	}

	code, body = e.do(t, "GET", "/listings?q=LENOVO", nil)
	if rows := items(t, body); len(rows) != 1 || !strings.Contains(rows[0]["title"].(string), "Lenovo") {
		t.Fatalf("search: %v", body)
	}
	code, body = e.do(t, "GET", fmt.Sprintf("/listings?category_id=%d&user_id=%d", e.leaf.ID, e.user.ID), nil)
	if body["total"] != 1.0 {
		t.Fatalf("category filter: %v", body)
	}
	tomorrow := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	today := time.Now().UTC().Format("2006-01-02")
	code, body = e.do(t, "GET", "/listings?created_from="+tomorrow, nil)
	if body["total"] != 0.0 {
		t.Fatalf("created_from: %v", body)
	}
	code, body = e.do(t, "GET", "/listings?created_from="+today+"&created_to="+today, nil)
	if body["total"] != 3.0 {
		t.Fatalf("created range: %v", body)
	}

	code, body = e.do(t, "GET", "/listings?status=bogus", nil)
	expect(t, code, 422, body)
	fieldErr(t, body, "status")
	code, body = e.do(t, "GET", "/listings?sort=password_hash", nil)
	expect(t, code, 422, body)
	code, body = e.do(t, "GET", "/listings?description=x", nil)
	expect(t, code, 422, body)

	// detail with preloads
	code, body = e.do(t, "GET", fmt.Sprintf("/listings/%d", a.ID), nil)
	expect(t, code, 200, body)
	if imgs := body["images"].([]any); len(imgs) != 2 || body["cover_url"] == "" {
		t.Fatalf("detail: %v", body)
	}
	code, body = e.do(t, "GET", "/listings/9999", nil)
	expect(t, code, 404, body)

	// users: listings_count, soft-deleted rows only with include_deleted
	code, body = e.do(t, "GET", fmt.Sprintf("/users?id=%d", e.user.ID), nil)
	if rows := items(t, body); len(rows) != 1 || rows[0]["listings_count"] != 3.0 || rows[0]["password_hash"] != nil {
		t.Fatalf("users row: %v", body)
	}
	code, body = e.do(t, "GET", "/users?role=admin", nil)
	if body["total"] != 1.0 {
		t.Fatalf("role filter: %v", body)
	}
}

func TestCategoriesCRUD(t *testing.T) {
	e := setup(t)
	code, body := e.do(t, "POST", "/categories", map[string]any{"name": "Auto", "slug": " AUTO ", "sort_order": 3, "is_active": false, "id": 999})
	expect(t, code, 201, body)
	if body["slug"] != "auto" || body["is_active"] != false || body["sort_order"] != 3.0 || body["id"] == 999.0 {
		t.Fatalf("created: %v", body)
	}
	id := uint(body["id"].(float64))

	code, body = e.do(t, "POST", "/categories", map[string]any{"slug": "x"})
	expect(t, code, 422, body)
	fieldErr(t, body, "name")
	code, body = e.do(t, "POST", "/categories", map[string]any{"name": "Auto 2", "slug": "auto"})
	expect(t, code, 409, body)
	code, body = e.do(t, "POST", "/categories", map[string]any{"name": "X", "slug": "x", "sort_order": "abc"})
	expect(t, code, 422, body)
	fieldErr(t, body, "sort_order")

	code, body = e.do(t, "PATCH", fmt.Sprintf("/categories/%d", id), map[string]any{"name": "Autoturisme", "parent_id": e.root.ID, "created_at": "2000-01-01"})
	expect(t, code, 200, body)
	if body["name"] != "Autoturisme" || body["parent_id"] != float64(e.root.ID) || body["parent_name"] != "Electronice" || body["slug"] != "auto" {
		t.Fatalf("patched: %v", body)
	}
	code, body = e.do(t, "PATCH", fmt.Sprintf("/categories/%d", id), map[string]any{"parent_id": nil, "is_active": true})
	expect(t, code, 200, body)
	if body["parent_id"] != nil || body["is_active"] != true {
		t.Fatalf("patched null: %v", body)
	}
	code, body = e.do(t, "PATCH", fmt.Sprintf("/categories/%d", id), map[string]any{"id": 5})
	expect(t, code, 422, body)

	// category in use by a listing -> 409
	e.listing(t, "Telefon folosit în stare foarte bună", models.ListingStatusActive, 100, e.leaf.ID)
	code, body = e.do(t, "DELETE", fmt.Sprintf("/categories/%d?hard=1", e.leaf.ID), nil)
	expect(t, code, 409, body)

	code, body = e.do(t, "DELETE", fmt.Sprintf("/categories/%d", id), nil)
	expect(t, code, 200, body)
	if body["hard"] != true {
		t.Fatalf("categories have no soft delete: %v", body)
	}
	var n int64
	e.db.Model(&models.Category{}).Where("id = ?", id).Count(&n)
	if n != 0 {
		t.Fatal("category not deleted")
	}
}

func TestUsersCRUD(t *testing.T) {
	e := setup(t)
	code, body := e.do(t, "POST", "/users", map[string]any{"email": " Radu@Example.com ", "name": "Radu", "password": "Secret123", "role": "user", "city": "Iași"})
	expect(t, code, 201, body)
	if body["email"] != "radu@example.com" || body["status"] != "active" || body["password_hash"] != nil || body["password"] != nil {
		t.Fatalf("user: %v", body)
	}
	id := uint(body["id"].(float64))
	w := testutil.DoJSON(t, e.r, "POST", "/api/v1/auth/login", map[string]any{"email": "radu@example.com", "password": "Secret123"}, "")
	if w.Code != 200 {
		t.Fatalf("login created user: %d %s", w.Code, w.Body.String())
	}

	code, body = e.do(t, "POST", "/users", map[string]any{"email": "bad", "name": "X"})
	expect(t, code, 422, body)
	fieldErr(t, body, "email")
	fieldErr(t, body, "password")
	code, body = e.do(t, "POST", "/users", map[string]any{"email": "radu@example.com", "name": "Radu", "password": "Secret123"})
	expect(t, code, 409, body)
	code, body = e.do(t, "POST", "/users", map[string]any{"email": "x@example.com", "name": "X", "password": "Secret123", "role": "god"})
	expect(t, code, 422, body)
	fieldErr(t, body, "role")

	code, body = e.do(t, "PATCH", fmt.Sprintf("/users/%d", id), map[string]any{"name": "Radu Pop", "lat": 47.1, "email_verified": true, "password": "AltaParola1"})
	expect(t, code, 200, body)
	if body["name"] != "Radu Pop" || body["lat"] != 47.1 || body["email_verified"] != true {
		t.Fatalf("patched: %v", body)
	}
	w = testutil.DoJSON(t, e.r, "POST", "/api/v1/auth/login", map[string]any{"email": "radu@example.com", "password": "AltaParola1"}, "")
	if w.Code != 200 {
		t.Fatalf("login after password change: %d", w.Code)
	}
	code, body = e.do(t, "PATCH", fmt.Sprintf("/users/%d", e.admin.ID), map[string]any{"role": "user"})
	expect(t, code, 422, body)

	// soft delete
	code, body = e.do(t, "DELETE", fmt.Sprintf("/users/%d", id), nil)
	expect(t, code, 200, body)
	if body["hard"] != false {
		t.Fatalf("soft: %v", body)
	}
	code, body = e.do(t, "GET", "/users?q=radu", nil)
	if body["total"] != 0.0 {
		t.Fatalf("soft-deleted user listed: %v", body)
	}
	code, body = e.do(t, "GET", "/users?q=radu&include_deleted=1", nil)
	if rows := items(t, body); len(rows) != 1 || rows[0]["deleted_at"] == nil {
		t.Fatalf("include_deleted: %v", body)
	}
	code, body = e.do(t, "GET", fmt.Sprintf("/users/%d", id), nil)
	expect(t, code, 200, body)
	code, body = e.do(t, "POST", fmt.Sprintf("/users/%d/restore", id), nil)
	expect(t, code, 200, body)
	if body["deleted_at"] != nil {
		t.Fatalf("restore: %v", body)
	}

	// hard delete
	code, body = e.do(t, "DELETE", fmt.Sprintf("/users/%d?hard=1", id), nil)
	expect(t, code, 200, body)
	var n int64
	e.db.Unscoped().Model(&models.User{}).Where("id = ?", id).Count(&n)
	if n != 0 {
		t.Fatal("user not hard-deleted")
	}
	code, body = e.do(t, "DELETE", fmt.Sprintf("/users/%d", e.admin.ID), nil)
	expect(t, code, 422, body)
}

func TestActions(t *testing.T) {
	e := setup(t)
	var tokens int64
	e.db.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked = ?", e.user.ID, false).Count(&tokens)
	if tokens == 0 {
		t.Fatal("expected refresh tokens after login")
	}

	code, body := e.do(t, "POST", fmt.Sprintf("/users/%d/ban", e.user.ID), nil)
	expect(t, code, 200, body)
	if body["status"] != "banned" {
		t.Fatalf("ban: %v", body)
	}
	e.db.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked = ?", e.user.ID, false).Count(&tokens)
	if tokens != 0 {
		t.Fatal("refresh tokens not revoked")
	}
	if w := testutil.DoJSON(t, e.r, "GET", "/api/v1/auth/me", nil, e.userTok); w.Code != http.StatusForbidden {
		t.Fatalf("banned user /me: %d", w.Code)
	}
	code, body = e.do(t, "POST", fmt.Sprintf("/users/%d/ban", e.admin.ID), nil)
	expect(t, code, 422, body)
	code, body = e.do(t, "POST", fmt.Sprintf("/users/%d/unban", e.user.ID), nil)
	expect(t, code, 200, body)
	if body["status"] != "active" {
		t.Fatalf("unban: %v", body)
	}
	code, body = e.do(t, "POST", fmt.Sprintf("/users/%d/make-admin", e.user.ID), nil)
	expect(t, code, 200, body)
	if body["role"] != "admin" {
		t.Fatalf("make-admin: %v", body)
	}
	code, body = e.do(t, "POST", "/users/9999/ban", nil)
	expect(t, code, 404, body)

	l := e.listing(t, "Canapea extensibilă trei locuri gri", models.ListingStatusPending, 900, e.root.ID)
	code, body = e.do(t, "POST", fmt.Sprintf("/listings/%d/approve", l.ID), nil)
	expect(t, code, 200, body)
	if body["status"] != "active" || body["published_at"] == nil || body["expires_at"] == nil {
		t.Fatalf("approve: %v", body)
	}
	pub, _ := time.Parse(time.RFC3339, body["published_at"].(string))
	exp, _ := time.Parse(time.RFC3339, body["expires_at"].(string))
	if d := exp.Sub(pub); d < models.ListingLifetime-time.Second || d > models.ListingLifetime+time.Second {
		t.Fatalf("expires_at - published_at = %v", d)
	}
	code, body = e.do(t, "POST", fmt.Sprintf("/listings/%d/approve", l.ID), nil)
	expect(t, code, 409, body)
	code, body = e.do(t, "POST", fmt.Sprintf("/listings/%d/promote", l.ID), nil)
	if body["is_promoted"] != true {
		t.Fatalf("promote: %v", body)
	}
	code, body = e.do(t, "POST", fmt.Sprintf("/listings/%d/promote", l.ID), nil)
	if body["is_promoted"] != false {
		t.Fatalf("unpromote: %v", body)
	}
	code, body = e.do(t, "POST", fmt.Sprintf("/listings/%d/remove", l.ID), nil)
	expect(t, code, 200, body)
	if body["status"] != "removed" {
		t.Fatalf("remove: %v", body)
	}

	rep := models.Report{ListingID: &l.ID, ReporterID: e.user.ID, Reason: models.ReportReasonScam, Status: models.ReportStatusOpen}
	must(t, e.db.Create(&rep).Error)
	code, body = e.do(t, "POST", fmt.Sprintf("/reports/%d/resolve", rep.ID), nil)
	expect(t, code, 200, body)
	if body["status"] != "resolved" || body["resolved_by"] != float64(e.admin.ID) || body["resolved_by_name"] != e.admin.Name || body["listing_title"] != l.Title {
		t.Fatalf("resolve: %v", body)
	}
	code, body = e.do(t, "POST", fmt.Sprintf("/reports/%d/dismiss", rep.ID), nil)
	if body["status"] != "dismissed" {
		t.Fatalf("dismiss: %v", body)
	}
}

func TestOtherTables(t *testing.T) {
	e := setup(t)
	l := e.listing(t, "Telefon Samsung Galaxy S21 impecabil", models.ListingStatusActive, 1500, e.leaf.ID)
	conv := models.Conversation{ListingID: l.ID, BuyerID: e.admin.ID, SellerID: e.user.ID, Status: models.ConversationStatusOpen}
	must(t, e.db.Create(&conv).Error)
	must(t, e.db.Create(&models.Message{ConversationID: conv.ID, SenderID: &e.admin.ID, Type: "text", Text: "Salut"}).Error)

	code, body := e.do(t, "GET", "/conversations", nil)
	expect(t, code, 200, body)
	row := items(t, body)[0]
	if row["listing_title"] != l.Title || row["buyer_name"] != e.admin.Name || row["seller_name"] != e.user.Name {
		t.Fatalf("conversation row: %v", row)
	}
	code, body = e.do(t, "GET", "/messages?q=salut", nil)
	if rows := items(t, body); len(rows) != 1 || rows[0]["sender_name"] != e.admin.Name {
		t.Fatalf("messages: %v", body)
	}

	code, body = e.do(t, "GET", "/refresh_tokens", nil)
	expect(t, code, 200, body)
	for _, r := range items(t, body) {
		if h := r["token_hash"].(string); !strings.HasSuffix(h, "…") || len([]rune(h)) != 9 {
			t.Fatalf("token hash not truncated: %q", h)
		}
	}

	// create a listing via the generic manager (ref generated, active -> published)
	code, body = e.do(t, "POST", "/listings", map[string]any{
		"user_id": e.user.ID, "category_id": e.leaf.ID, "title": "Telefon nou-nouț în cutie sigilată",
		"description": "Descriere completă a produsului", "price": "1200", "status": "active", "condition": "new",
	})
	expect(t, code, 201, body)
	if !strings.HasPrefix(body["ref"].(string), "SV-") || body["published_at"] == nil || body["price"] != 1200.0 {
		t.Fatalf("listing create: %v", body)
	}
	code, body = e.do(t, "POST", "/listings", map[string]any{
		"user_id": 4242, "category_id": e.leaf.ID, "title": "Telefon nou-nouț în cutie sigilată", "description": "x",
	})
	expect(t, code, 409, body)

	code, body = e.do(t, "POST", "/notifications", map[string]any{"user_id": e.user.ID, "type": "system", "title": "Salut", "data": map[string]any{"a": 1}})
	expect(t, code, 201, body)
	if body["data"] != `{"a":1}` {
		t.Fatalf("json data: %v", body)
	}
	code, body = e.do(t, "POST", "/reviews", map[string]any{"reviewer_id": e.admin.ID, "seller_id": e.user.ID, "rating": 7})
	expect(t, code, 422, body)
	fieldErr(t, body, "rating")
}

func TestStats(t *testing.T) {
	e := setup(t)
	other := models.Category{Name: "Auto", Slug: "auto", IsActive: true}
	must(t, e.db.Create(&other).Error)
	l1 := e.listing(t, "Telefon Samsung Galaxy S21 impecabil", models.ListingStatusActive, 1500, e.leaf.ID)
	e.listing(t, "Laptop Lenovo ThinkPad T480 i5", models.ListingStatusActive, 2200, e.root.ID)
	e.listing(t, "Dacia Logan 2015 benzină 1.2", models.ListingStatusActive, 3000, other.ID)
	sold := e.listing(t, "Bicicletă Pegas Strada 1 retro", models.ListingStatusSold, 800, other.ID)
	must(t, e.db.Model(&l1).Update("views_count", 12).Error)
	must(t, e.db.Create(&models.Transaction{ListingID: sold.ID, SellerID: e.user.ID, BuyerID: &e.admin.ID, Amount: 750, Currency: "RON"}).Error)
	must(t, e.db.Create(&models.Report{ListingID: &l1.ID, ReporterID: e.admin.ID, Reason: "scam", Status: "open"}).Error)
	old := models.User{Email: "old@example.com", Name: "Vechi", PasswordHash: "x", Role: "user", Status: "active"}
	must(t, e.db.Create(&old).Error)
	must(t, e.db.Model(&old).Update("created_at", time.Now().UTC().AddDate(0, 0, -10)).Error)

	code, body := e.do(t, "GET", "/stats/overview", nil)
	expect(t, code, 200, body)
	for _, k := range []string{"users_total", "users_new_7d", "listings_total", "listings_active", "listings_new_7d", "listings_sold",
		"conversations_total", "messages_total", "offers_total", "offers_accepted", "reports_open", "reviews_total",
		"transactions_total", "transactions_volume", "views_total", "top_categories", "latest_listings", "latest_users"} {
		if _, ok := body[k]; !ok {
			t.Errorf("missing %s", k)
		}
	}
	if body["users_total"] != 3.0 || body["users_new_7d"] != 2.0 || body["listings_total"] != 4.0 || body["listings_active"] != 3.0 ||
		body["listings_sold"] != 1.0 || body["transactions_volume"] != 750.0 || body["views_total"] != 12.0 || body["reports_open"] != 1.0 {
		t.Fatalf("overview: %v", body)
	}
	top := body["top_categories"].([]any)
	first := top[0].(map[string]any)
	if len(top) != 2 || first["category"] != "Electronice" || first["count"] != 2.0 {
		t.Fatalf("top categories: %v", top)
	}
	if ll := body["latest_listings"].([]any); len(ll) != 4 || ll[0].(map[string]any)["user_name"] == nil {
		t.Fatalf("latest listings: %v", ll)
	}
	if lu := body["latest_users"].([]any); len(lu) != 3 {
		t.Fatalf("latest users: %v", lu)
	}

	code, body = e.do(t, "GET", "/stats/timeseries?metric=users&days=14", nil)
	expect(t, code, 200, body)
	pts := body["points"].([]any)
	if len(pts) != 14 {
		t.Fatalf("points: %d", len(pts))
	}
	last := pts[13].(map[string]any)
	tenAgo := pts[3].(map[string]any)
	if last["date"] != time.Now().UTC().Format("2006-01-02") || last["value"] != 2.0 || tenAgo["value"] != 1.0 || body["total"] != 3.0 {
		t.Fatalf("timeseries: %v", body)
	}
	if pts[5].(map[string]any)["value"] != 0.0 {
		t.Fatal("missing zero day")
	}
	code, body = e.do(t, "GET", "/stats/timeseries?metric=views", nil)
	expect(t, code, 200, body)
	if len(body["points"].([]any)) != 30 || body["total"] != 12.0 {
		t.Fatalf("views: %v", body)
	}
	for _, m := range []string{"listings", "messages", "offers", "transactions"} {
		code, body = e.do(t, "GET", "/stats/timeseries?metric="+m+"&days=7", nil)
		expect(t, code, 200, body)
	}
	code, body = e.do(t, "GET", "/stats/timeseries?metric=bogus", nil)
	expect(t, code, 422, body)
	code, body = e.do(t, "GET", "/stats/timeseries?days=0", nil)
	expect(t, code, 422, body)
}
