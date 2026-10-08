package cities_test

import (
	"net/http"
	"testing"

	"sevinde/internal/testutil"
)

func TestCities(t *testing.T) {
	r, _ := testutil.NewTestServer(t)
	w := testutil.DoJSON(t, r, "GET", "/api/v1/cities", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	items := testutil.Decode(t, w)["items"].([]any)
	if len(items) < 40 {
		t.Fatalf("expected >= 40 cities, got %d", len(items))
	}
	found := false
	for _, it := range items {
		c := it.(map[string]any)
		if c["name"] == "Cluj-Napoca" && c["county"] == "Cluj" && c["lat"].(float64) > 46 && c["lng"].(float64) > 23 {
			found = true
		}
	}
	if !found {
		t.Fatal("Cluj-Napoca missing")
	}
}
