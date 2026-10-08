package categories_test

import (
	"net/http"
	"testing"

	"sevinde/internal/handlers/categories"
	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

func TestCategoriesTree(t *testing.T) {
	r, deps := testutil.NewTestServer(t)
	el := models.Category{Name: "Electronice", Slug: "electronice", Icon: "M9 3h6", SortOrder: 20, IsActive: true}
	auto := models.Category{Name: "Auto", Slug: "auto", Icon: "M5 16", SortOrder: 10, IsActive: true}
	hidden := models.Category{Name: "Ascuns", Slug: "ascuns", SortOrder: 5, IsActive: true}
	deps.DB.Create(&el)
	deps.DB.Create(&auto)
	deps.DB.Create(&hidden)
	deps.DB.Model(&hidden).Update("is_active", false)
	tel := models.Category{Name: "Telefoane", Slug: "telefoane", ParentID: &el.ID, SortOrder: 2, IsActive: true}
	lap := models.Category{Name: "Laptopuri", Slug: "laptopuri", ParentID: &el.ID, SortOrder: 1, IsActive: true}
	deps.DB.Create(&tel)
	deps.DB.Create(&lap)

	w := testutil.DoJSON(t, r, "GET", "/api/v1/categories", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	items := testutil.Decode(t, w)["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("expected 2 active roots, got %d: %v", len(items), items)
	}
	first := items[0].(map[string]any)
	second := items[1].(map[string]any)
	if first["slug"] != "auto" || second["slug"] != "electronice" || second["icon"] != "M9 3h6" {
		t.Fatalf("bad order/fields: %v %v", first, second)
	}
	if len(first["children"].([]any)) != 0 {
		t.Fatal("auto must have no children")
	}
	ch := second["children"].([]any)
	if len(ch) != 2 || ch[0].(map[string]any)["slug"] != "laptopuri" {
		t.Fatalf("children = %v", ch)
	}

	ids, err := categories.DescendantIDs(deps.DB, el.ID)
	if err != nil || len(ids) != 3 {
		t.Fatalf("descendants = %v %v", ids, err)
	}
}
