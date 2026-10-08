package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func ctx(target string, body string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest("POST", target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest("GET", target, nil)
	}
	c.Request = req
	return c, w
}

func TestPaginate(t *testing.T) {
	cases := []struct {
		q             string
		page, perPage int
	}{
		{"", 1, 20},
		{"?page=3&per_page=50", 3, 50},
		{"?page=0&per_page=0", 1, 20},
		{"?page=-2&per_page=1000", 1, 100},
		{"?page=abc&per_page=xyz", 1, 20},
		{"?per_page=100", 1, 100},
	}
	for _, tc := range cases {
		c, _ := ctx("/x"+tc.q, "")
		p, pp := Paginate(c)
		if p != tc.page || pp != tc.perPage {
			t.Errorf("%q: got %d/%d want %d/%d", tc.q, p, pp, tc.page, tc.perPage)
		}
	}
	if Offset(3, 20) != 40 {
		t.Fatal("offset")
	}
}

func TestPaged(t *testing.T) {
	var items []string
	h := Paged(items, 0, 1, 20)
	b, _ := json.Marshal(h)
	if !strings.Contains(string(b), `"items":[]`) {
		t.Fatalf("nil slice must render []: %s", b)
	}
	h = Paged([]int{1, 2}, 12, 2, 2)
	if h["total"] != int64(12) || h["page"] != 2 || h["per_page"] != 2 {
		t.Fatalf("paged = %v", h)
	}
}

func TestBindJSONValidation(t *testing.T) {
	type req struct {
		Title string `json:"title" binding:"required,min=3"`
		Price int    `json:"price" binding:"gte=0"`
	}
	c, w := ctx("/x", `{"title":"ab","price":-1}`)
	var r req
	if BindJSON(c, &r) {
		t.Fatal("expected failure")
	}
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", w.Code)
	}
	var out struct {
		Error struct {
			Code   string            `json:"code"`
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if out.Error.Code != CodeValidation || out.Error.Fields["title"] == "" || out.Error.Fields["price"] == "" {
		t.Fatalf("body = %s", w.Body.String())
	}

	c, w = ctx("/x", `{bad json`)
	if BindJSON(c, &r) || w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("malformed json: %d", w.Code)
	}
	c, _ = ctx("/x", `{"title":"abc","price":5}`)
	if !BindJSON(c, &r) || r.Title != "abc" {
		t.Fatal("valid body rejected")
	}
}

func TestParseIDAndError(t *testing.T) {
	c, w := ctx("/x", "")
	c.Params = gin.Params{{Key: "id", Value: "42"}}
	if id, ok := ParseID(c, "id"); !ok || id != 42 {
		t.Fatal("parse 42")
	}
	c.Params = gin.Params{{Key: "id", Value: "abc"}}
	if _, ok := ParseID(c, "id"); ok || w.Code != http.StatusNotFound {
		t.Fatalf("parse abc: %d", w.Code)
	}
	c, w = ctx("/x", "")
	Error(c, http.StatusConflict, CodeConflict, "msg")
	if w.Code != 409 || !strings.Contains(w.Body.String(), `"code":"conflict"`) {
		t.Fatal(w.Body.String())
	}
}
