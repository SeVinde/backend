package serialize

import (
	"testing"

	"github.com/gin-gonic/gin"
	"time"

	"sevinde/internal/models"
)

func TestPriceLabel(t *testing.T) {
	cases := []struct {
		amount float64
		cur    string
		want   string
	}{
		{1200, "RON", "1 200 lei"},
		{85, "RON", "85 lei"},
		{850, "", "850 lei"},
		{0, "RON", "0 lei"},
		{1234567, "RON", "1 234 567 lei"},
		{1200, "EUR", "1 200 €"},
		{999, "eur", "999 €"},
		{100000, "RON", "100 000 lei"},
		{85.5, "RON", "85,50 lei"},
		{1900, "USD", "1 900 USD"},
	}
	for _, c := range cases {
		if got := PriceLabel(c.amount, c.cur); got != c.want {
			t.Errorf("PriceLabel(%v,%q) = %q, want %q", c.amount, c.cur, got, c.want)
		}
	}
}

func TestResponseTimeLabel(t *testing.T) {
	cases := map[float64]string{0.2: "< 1 oră", 1.2: "~1 oră", 3: "~3 ore", 21: "~21 de ore", 30: "~1 zi", 72: "~3 zile"}
	for h, want := range cases {
		if got := ResponseTimeLabel(h); got != want {
			t.Errorf("ResponseTimeLabel(%v) = %q, want %q", h, got, want)
		}
	}
}

func TestAbsURL(t *testing.T) {
	SetBaseURL("http://x.test/")
	defer SetBaseURL("http://localhost:8080")
	if got := AbsURL("/uploads/a.jpg"); got != "http://x.test/uploads/a.jpg" {
		t.Fatal(got)
	}
	if got := AbsURL("https://cdn/a.jpg"); got != "https://cdn/a.jpg" {
		t.Fatal(got)
	}
	if AbsURL("") != "" {
		t.Fatal("empty must stay empty")
	}
}

func TestListingAndChat(t *testing.T) {
	now := time.Now()
	l := &models.Listing{ID: 7, Title: "Bicicletă de oraș Pegas", Description: string(make([]rune, 0)), Price: 850, Currency: "RON",
		Category:  models.Category{ID: 3, Name: "Sport", Slug: "sport"},
		User:      models.User{ID: 2, Name: "Ioana"},
		Images:    []models.ListingImage{{ID: 2, URL: "/uploads/b.jpg", SortOrder: 1}, {ID: 1, URL: "/uploads/a.jpg", SortOrder: 0}},
		CreatedAt: now, UpdatedAt: now}
	h := Listing(l, 0, nil, nil)
	if h["price_label"] != "850 lei" {
		t.Fatal(h["price_label"])
	}
	if _, ok := h["is_favorite"]; ok {
		t.Fatal("anonymous must not have is_favorite")
	}
	h = Listing(l, 5, map[uint]bool{7: true}, nil)
	if h["is_favorite"] != true {
		t.Fatal("expected favorite")
	}
	if s := ListingShort(l); s["image_url"] != AbsURL("/uploads/a.jpg") {
		t.Fatalf("cover = %v", s["image_url"])
	}
	seller := uint(2)
	conv := &models.Conversation{ID: 1, ListingID: 7, Listing: *l, BuyerID: 5, Buyer: models.User{ID: 5, Name: "Radu"},
		SellerID: 2, Seller: models.User{ID: 2, Name: "Ioana"}, BuyerUnread: 3, SellerUnread: 1}
	msg := &models.Message{ID: 9, ConversationID: 1, SenderID: &seller, Type: "text", Text: "Salut"}
	c := Conversation(conv, 5, msg, nil, nil)
	if c["role"] != "buy" || c["unread_count"] != 3 {
		t.Fatalf("buyer view wrong: %v %v", c["role"], c["unread_count"])
	}
	if c["other_user"].(gin.H)["id"] != uint(2) {
		t.Fatal("other user must be seller")
	}
	if c["last_message"].(gin.H)["is_mine"] != false {
		t.Fatal("is_mine must be false for buyer")
	}
	if Message(msg, 2)["is_mine"] != true {
		t.Fatal("is_mine must be true for seller")
	}
	o := &models.Offer{ID: 3, Amount: 1900, Currency: "RON"}
	if Offer(o)["amount_label"] != "1 900 lei" {
		t.Fatal("bad amount label")
	}
}
