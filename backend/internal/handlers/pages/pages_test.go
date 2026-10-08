package pages_test

import (
	"testing"

	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

func TestPublicPages(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	pages := []models.Page{
		{Slug: "help", Title: "Ajutor", Body: "# Ajutor\n\ntext", SortOrder: 2, IsPublished: true},
		{Slug: "terms", Title: "Termeni și condiții", Body: "# Termeni", SortOrder: 1, IsPublished: true},
		{Slug: "draft", Title: "Ciornă", Body: "secret", SortOrder: 0, IsPublished: true},
	}
	for i := range pages {
		if err := deps.DB.Create(&pages[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	// is_published has a DB default (true): set false explicitly.
	deps.DB.Model(&models.Page{}).Where("slug = ?", "draft").Update("is_published", false)

	w := testutil.DoJSON(t, r, "GET", "/api/v1/pages", nil, "")
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	items := testutil.Decode(t, w)["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("items: %v", items)
	}
	first := items[0].(map[string]any)
	if first["slug"] != "terms" || first["title"] != "Termeni și condiții" || first["sort_order"] != 1.0 || first["body"] != nil {
		t.Fatalf("first: %v", first)
	}

	w = testutil.DoJSON(t, r, "GET", "/api/v1/pages/help", nil, "")
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	p := testutil.Decode(t, w)
	if p["slug"] != "help" || p["title"] != "Ajutor" || p["body"] != "# Ajutor\n\ntext" || p["updated_at"] == "" || p["updated_at"] == nil {
		t.Fatalf("page: %v", p)
	}
	for _, slug := range []string{"draft", "missing"} {
		if w := testutil.DoJSON(t, r, "GET", "/api/v1/pages/"+slug, nil, ""); w.Code != 404 {
			t.Fatalf("%s: %d %s", slug, w.Code, w.Body.String())
		}
	}
}
