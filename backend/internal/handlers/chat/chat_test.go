package chat_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/models"
	"sevinde/internal/testutil"
)

type env struct {
	t                       *testing.T
	r                       *gin.Engine
	deps                    app.Deps
	seller                  string
	buyer                   string
	other                   string
	sellerU, buyerU, otherU models.User
	listing                 models.Listing
}

var refCounter int

func newEnv(t *testing.T) *env {
	t.Helper()
	r, deps := testutil.NewTestServer(t)
	e := &env{t: t, r: r, deps: deps}
	e.seller, e.sellerU = testutil.RegisterAndLogin(t, r, "ioana@example.com")
	e.buyer, e.buyerU = testutil.RegisterAndLogin(t, r, "radu@example.com")
	e.other, e.otherU = testutil.RegisterAndLogin(t, r, "mihai@example.com")
	e.listing = makeListing(t, deps.DB, e.sellerU.ID, models.ListingStatusActive, true)
	return e
}

func makeListing(t *testing.T, db *gorm.DB, owner uint, status string, acceptsOffers bool) models.Listing {
	t.Helper()
	var cat models.Category
	if err := db.Where(models.Category{Slug: "electronice"}).Attrs(models.Category{Name: "Electronice", IsActive: true}).FirstOrCreate(&cat).Error; err != nil {
		t.Fatal(err)
	}
	refCounter++
	now := time.Now().UTC()
	l := models.Listing{
		UserID: owner, CategoryID: cat.ID, Title: "Bicicletă de oraș Pegas Strada",
		Description: "Bicicletă în stare foarte bună, folosită puțin.", Price: 2000, Currency: "RON",
		Condition: models.ConditionUsed, AcceptsOffers: acceptsOffers, Status: status,
		City: "Cluj-Napoca", Lat: 46.77, Lng: 23.59, PublishedAt: &now,
		Ref:    fmt.Sprintf("SV-T%06d", refCounter),
		Images: []models.ListingImage{{URL: "/uploads/listings/a.jpg"}},
	}
	if err := db.Create(&l).Error; err != nil {
		t.Fatal(err)
	}
	return l
}

func (e *env) do(method, path string, body any, token string, want int) map[string]any {
	e.t.Helper()
	w := testutil.DoJSON(e.t, e.r, method, path, body, token)
	if w.Code != want {
		e.t.Fatalf("%s %s: got %d want %d: %s", method, path, w.Code, want, w.Body.String())
	}
	if w.Body.Len() == 0 {
		return nil
	}
	return testutil.Decode(e.t, w)
}

func (e *env) openConversation() uint {
	e.t.Helper()
	m := e.do("POST", "/api/v1/conversations", map[string]any{"listing_id": e.listing.ID}, e.buyer, http.StatusCreated)
	return uint(m["id"].(float64))
}

func id(m map[string]any) uint { return uint(m["id"].(float64)) }

func errCode(t *testing.T, m map[string]any) string {
	t.Helper()
	return m["error"].(map[string]any)["code"].(string)
}

func TestCreateConversation(t *testing.T) {
	e := newEnv(t)
	conv := e.do("POST", "/api/v1/conversations", map[string]any{"listing_id": e.listing.ID}, e.buyer, http.StatusCreated)
	if conv["role"] != "buy" || conv["status"] != "open" {
		t.Fatalf("unexpected conversation %v", conv)
	}
	if conv["other_user"].(map[string]any)["id"] != float64(e.sellerU.ID) {
		t.Fatal("other_user must be the seller")
	}
	if l := conv["listing"].(map[string]any); l["price_label"] != "2 000 lei" || l["image_url"] != testutil.TestBaseURL+"/uploads/listings/a.jpg" {
		t.Fatalf("listing short %v", l)
	}
	// find: same conversation, 200
	again := e.do("POST", "/api/v1/conversations", map[string]any{"listing_id": e.listing.ID}, e.buyer, http.StatusOK)
	if id(again) != id(conv) {
		t.Fatal("expected same conversation")
	}
	// owner cannot open with himself
	m := e.do("POST", "/api/v1/conversations", map[string]any{"listing_id": e.listing.ID}, e.seller, http.StatusUnprocessableEntity)
	if errCode(t, m) != "validation_error" {
		t.Fatal(m)
	}
	// missing listing / non-active listing / validation / unauthenticated
	e.do("POST", "/api/v1/conversations", map[string]any{"listing_id": 99999}, e.buyer, http.StatusNotFound)
	draft := makeListing(t, e.deps.DB, e.sellerU.ID, models.ListingStatusDraft, true)
	e.do("POST", "/api/v1/conversations", map[string]any{"listing_id": draft.ID}, e.buyer, http.StatusConflict)
	e.do("POST", "/api/v1/conversations", map[string]any{}, e.buyer, http.StatusUnprocessableEntity)
	e.do("POST", "/api/v1/conversations", map[string]any{"listing_id": e.listing.ID}, "", http.StatusUnauthorized)

	// the seller does not see an empty conversation; the buyer does
	list := e.do("GET", "/api/v1/conversations", nil, e.seller, http.StatusOK)
	if list["total"] != float64(0) {
		t.Fatalf("seller should not see empty conversation: %v", list)
	}
	list = e.do("GET", "/api/v1/conversations?role=buy", nil, e.buyer, http.StatusOK)
	if list["total"] != float64(1) {
		t.Fatalf("buyer list %v", list)
	}
	e.do("GET", "/api/v1/conversations?role=bogus", nil, e.buyer, http.StatusUnprocessableEntity)
}

func TestMessagesUnreadAndRead(t *testing.T) {
	e := newEnv(t)
	cid := e.openConversation()
	base := fmt.Sprintf("/api/v1/conversations/%d", cid)

	msg := e.do("POST", base+"/messages", map[string]any{"text": "  Bună! Mai este disponibilă?  "}, e.buyer, http.StatusCreated)
	if msg["text"] != "Bună! Mai este disponibilă?" || msg["is_mine"] != true || msg["type"] != "text" {
		t.Fatalf("message %v", msg)
	}
	e.do("POST", base+"/messages", map[string]any{"text": "Pot veni azi."}, e.buyer, http.StatusCreated)
	e.do("POST", base+"/messages", map[string]any{"text": "   "}, e.buyer, http.StatusUnprocessableEntity)
	long := make([]rune, 2001)
	for i := range long {
		long[i] = 'ă'
	}
	e.do("POST", base+"/messages", map[string]any{"text": string(long)}, e.buyer, http.StatusUnprocessableEntity)

	// seller: unread 2, conversation listed with last_message
	list := e.do("GET", "/api/v1/conversations?role=sell", nil, e.seller, http.StatusOK)
	items := list["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("seller list %v", list)
	}
	cv := items[0].(map[string]any)
	if cv["unread_count"] != float64(2) || cv["role"] != "sell" {
		t.Fatalf("seller view %v", cv)
	}
	if lm := cv["last_message"].(map[string]any); lm["text"] != "Pot veni azi." || lm["is_mine"] != false {
		t.Fatalf("last message %v", lm)
	}
	if cv["other_user"].(map[string]any)["id"] != float64(e.buyerU.ID) {
		t.Fatal("other_user must be buyer for seller")
	}
	counts := list["counts"].(map[string]any)
	if counts["sell"] != float64(1) || counts["sell_unread"] != float64(1) || counts["buy"] != float64(0) {
		t.Fatalf("counts %v", counts)
	}
	// buyer: unread 0
	conv := e.do("GET", base, nil, e.buyer, http.StatusOK)
	if conv["unread_count"] != float64(0) {
		t.Fatalf("buyer unread %v", conv["unread_count"])
	}

	// notification "message" for the seller
	var n int64
	e.deps.DB.Model(&models.Notification{}).Where("user_id = ? AND type = ?", e.sellerU.ID, models.NotificationTypeMessage).Count(&n)
	if n != 2 {
		t.Fatalf("expected 2 message notifications, got %d", n)
	}

	// seller replies, reads
	e.do("POST", base+"/messages", map[string]any{"text": "Da, este."}, e.seller, http.StatusCreated)
	r := e.do("POST", base+"/read", nil, e.seller, http.StatusOK)
	if r["marked"] != float64(2) {
		t.Fatalf("read %v", r)
	}
	conv = e.do("GET", base, nil, e.seller, http.StatusOK)
	if conv["unread_count"] != float64(0) {
		t.Fatal("seller unread must be reset")
	}
	conv = e.do("GET", base, nil, e.buyer, http.StatusOK)
	if conv["unread_count"] != float64(1) {
		t.Fatalf("buyer unread %v", conv["unread_count"])
	}

	// messages ascending, read_at set on buyer messages, not on seller's
	msgs := e.do("GET", base+"/messages", nil, e.buyer, http.StatusOK)["items"].([]any)
	if len(msgs) != 3 {
		t.Fatalf("messages %v", msgs)
	}
	first, last := msgs[0].(map[string]any), msgs[2].(map[string]any)
	if first["id"].(float64) >= last["id"].(float64) {
		t.Fatal("messages must be ascending")
	}
	if first["read_at"] == nil || last["read_at"] != nil || last["is_mine"] != false || first["is_mine"] != true {
		t.Fatalf("read flags %v / %v", first, last)
	}
	// paging
	after := e.do("GET", fmt.Sprintf("%s/messages?after_id=%d", base, int(first["id"].(float64))), nil, e.buyer, http.StatusOK)
	if len(after["items"].([]any)) != 2 || after["has_more"] != false {
		t.Fatalf("after_id %v", after)
	}
	before := e.do("GET", fmt.Sprintf("%s/messages?before_id=%d&limit=1", base, int(last["id"].(float64))), nil, e.buyer, http.StatusOK)
	bi := before["items"].([]any)
	if len(bi) != 1 || before["has_more"] != true || bi[0].(map[string]any)["text"] != "Pot veni azi." {
		t.Fatalf("before_id %v", before)
	}
	e.do("GET", base+"/messages?after_id=x", nil, e.buyer, http.StatusUnprocessableEntity)
}

func TestForbiddenForNonParticipants(t *testing.T) {
	e := newEnv(t)
	cid := e.openConversation()
	base := fmt.Sprintf("/api/v1/conversations/%d", cid)
	e.do("POST", base+"/messages", map[string]any{"text": "Salut"}, e.buyer, http.StatusCreated)
	offer := e.do("POST", base+"/offers", map[string]any{"amount": 1800}, e.buyer, http.StatusCreated)
	oid := id(offer)

	for _, tc := range []struct{ method, path string }{
		{"GET", base},
		{"GET", base + "/messages"},
		{"POST", base + "/messages"},
		{"POST", base + "/read"},
		{"POST", base + "/offers"},
		{"POST", fmt.Sprintf("/api/v1/offers/%d/accept", oid)},
		{"POST", fmt.Sprintf("/api/v1/offers/%d/decline", oid)},
		{"POST", fmt.Sprintf("/api/v1/offers/%d/counter", oid)},
	} {
		w := testutil.DoJSON(t, e.r, tc.method, tc.path, map[string]any{"text": "x", "amount": 10}, e.other)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s %s: got %d, want 403", tc.method, tc.path, w.Code)
		}
	}
	// the author of an offer cannot accept it
	e.do("POST", fmt.Sprintf("/api/v1/offers/%d/accept", oid), nil, e.buyer, http.StatusForbidden)
	e.do("GET", "/api/v1/conversations/99999", nil, e.buyer, http.StatusNotFound)
	e.do("POST", "/api/v1/offers/99999/accept", nil, e.seller, http.StatusNotFound)
	list := e.do("GET", "/api/v1/conversations", nil, e.other, http.StatusOK)
	if list["total"] != float64(0) {
		t.Fatal("non participant must not see the conversation")
	}
}

func TestOfferCounterAccept(t *testing.T) {
	e := newEnv(t)
	cid := e.openConversation()
	base := fmt.Sprintf("/api/v1/conversations/%d", cid)

	e.do("POST", base+"/offers", map[string]any{"amount": 0}, e.buyer, http.StatusUnprocessableEntity)
	e.do("POST", base+"/offers", map[string]any{}, e.buyer, http.StatusUnprocessableEntity)

	o1 := e.do("POST", base+"/offers", map[string]any{"amount": 1700}, e.buyer, http.StatusCreated)
	if o1["status"] != "pending" || o1["amount_label"] != "1 700 lei" || o1["to_user_id"] != float64(e.sellerU.ID) {
		t.Fatalf("offer %v", o1)
	}
	// a second offer from the same user counters the first one
	o2 := e.do("POST", base+"/offers", map[string]any{"amount": 1800}, e.buyer, http.StatusCreated)
	var old models.Offer
	e.deps.DB.First(&old, id(o1))
	if old.Status != models.OfferStatusCountered {
		t.Fatalf("previous pending offer must be countered, got %s", old.Status)
	}
	// seller counters o2 with 1 950
	co := e.do("POST", fmt.Sprintf("/api/v1/offers/%d/counter", id(o2)), map[string]any{"amount": 1950}, e.seller, http.StatusCreated)
	if co["from_user_id"] != float64(e.sellerU.ID) || co["to_user_id"] != float64(e.buyerU.ID) || co["status"] != "pending" {
		t.Fatalf("counter %v", co)
	}
	if co["message"].(map[string]any)["type"] != "offer" {
		t.Fatal("counter must create an offer message")
	}
	e.deps.DB.First(&old, id(o2))
	if old.Status != models.OfferStatusCountered {
		t.Fatalf("countered offer status %s", old.Status)
	}
	// acting again on a non-pending offer -> 409
	e.do("POST", fmt.Sprintf("/api/v1/offers/%d/accept", id(o2)), nil, e.seller, http.StatusConflict)
	// only the recipient (buyer) may accept the counter offer
	e.do("POST", fmt.Sprintf("/api/v1/offers/%d/accept", id(co)), nil, e.seller, http.StatusForbidden)

	acc := e.do("POST", fmt.Sprintf("/api/v1/offers/%d/accept", id(co)), nil, e.buyer, http.StatusOK)
	if acc["status"] != "accepted" || acc["conversation_status"] != "reserved" {
		t.Fatalf("accept %v", acc)
	}
	var l models.Listing
	e.deps.DB.First(&l, e.listing.ID)
	if l.Status != models.ListingStatusReserved || l.BuyerID == nil || *l.BuyerID != e.buyerU.ID {
		t.Fatalf("listing after accept: status=%s buyer=%v", l.Status, l.BuyerID)
	}
	var sys models.Message
	e.deps.DB.Where("conversation_id = ? AND type = ?", cid, models.MessageTypeSystem).Last(&sys)
	if sys.Text != "Ofertă acceptată · 1 950 lei" || sys.SenderID != nil {
		t.Fatalf("system message %+v", sys)
	}

	// messages include the offers with their current status
	msgs := e.do("GET", base+"/messages", nil, e.buyer, http.StatusOK)["items"].([]any)
	types := ""
	for _, m := range msgs {
		mm := m.(map[string]any)
		types += mm["type"].(string)[:1]
		if mm["type"] == "offer" && mm["offer"] == nil {
			t.Fatalf("offer message without offer: %v", mm)
		}
	}
	if types != "ooos" { // offer, offer, counter-offer, system
		t.Fatalf("message types %q", types)
	}
	if st := msgs[0].(map[string]any)["offer"].(map[string]any)["status"]; st != "countered" {
		t.Fatalf("first offer status %v", st)
	}
	conv := e.do("GET", base, nil, e.seller, http.StatusOK)
	if conv["status"] != "reserved" || conv["last_offer"].(map[string]any)["status"] != "accepted" {
		t.Fatalf("conversation %v", conv)
	}
	if conv["last_message"].(map[string]any)["type"] != "system" {
		t.Fatal("last message must be the system message")
	}

	// notifications: seller = 2 offers + "accepted" (author of the counter); buyer = the counter offer
	var sellerOffers, buyerOffers int64
	e.deps.DB.Model(&models.Notification{}).Where("user_id = ? AND type = 'offer'", e.sellerU.ID).Count(&sellerOffers)
	e.deps.DB.Model(&models.Notification{}).Where("user_id = ? AND type = 'offer'", e.buyerU.ID).Count(&buyerOffers)
	if sellerOffers != 3 || buyerOffers != 1 {
		t.Fatalf("offer notifications seller=%d buyer=%d", sellerOffers, buyerOffers)
	}
}

func TestAcceptDeclinesOtherPending(t *testing.T) {
	e := newEnv(t)
	cid := e.openConversation()
	base := fmt.Sprintf("/api/v1/conversations/%d", cid)
	buyerOffer := e.do("POST", base+"/offers", map[string]any{"amount": 1500}, e.buyer, http.StatusCreated)
	sellerOffer := e.do("POST", base+"/offers", map[string]any{"amount": 1900}, e.seller, http.StatusCreated)
	e.do("POST", fmt.Sprintf("/api/v1/offers/%d/accept", id(sellerOffer)), nil, e.buyer, http.StatusOK)
	var o models.Offer
	e.deps.DB.First(&o, id(buyerOffer))
	if o.Status != models.OfferStatusDeclined {
		t.Fatalf("other pending offer must be declined, got %s", o.Status)
	}
	var sys models.Message
	e.deps.DB.Where("type = ?", models.MessageTypeSystem).First(&sys)
	if sys.Text != "Ofertă acceptată · 1 900 lei" {
		t.Fatal(sys.Text)
	}
}

func TestDecline(t *testing.T) {
	e := newEnv(t)
	cid := e.openConversation()
	base := fmt.Sprintf("/api/v1/conversations/%d", cid)
	o := e.do("POST", base+"/offers", map[string]any{"amount": 1000}, e.buyer, http.StatusCreated)
	d := e.do("POST", fmt.Sprintf("/api/v1/offers/%d/decline", id(o)), nil, e.seller, http.StatusOK)
	if d["status"] != "declined" || d["message"].(map[string]any)["text"] != "Ofertă refuzată" {
		t.Fatalf("decline %v", d)
	}
	e.do("POST", fmt.Sprintf("/api/v1/offers/%d/decline", id(o)), nil, e.seller, http.StatusConflict)
	var l models.Listing
	e.deps.DB.First(&l, e.listing.ID)
	if l.Status != models.ListingStatusActive {
		t.Fatal("decline must not change the listing")
	}
	// buyer gets an unread for the system message + an offer notification
	conv := e.do("GET", base, nil, e.buyer, http.StatusOK)
	if conv["unread_count"] != float64(1) || conv["status"] != "open" {
		t.Fatalf("conv after decline %v", conv)
	}
	var n int64
	e.deps.DB.Model(&models.Notification{}).Where("user_id = ? AND type = 'offer'", e.buyerU.ID).Count(&n)
	if n != 1 {
		t.Fatalf("decline notification count %d", n)
	}
}

func TestOffersRequireAcceptsOffers(t *testing.T) {
	e := newEnv(t)
	noOffers := makeListing(t, e.deps.DB, e.sellerU.ID, models.ListingStatusActive, false)
	m := e.do("POST", "/api/v1/conversations", map[string]any{"listing_id": noOffers.ID}, e.buyer, http.StatusCreated)
	e.do("POST", fmt.Sprintf("/api/v1/conversations/%d/offers", id(m)), map[string]any{"amount": 100}, e.buyer, http.StatusUnprocessableEntity)

	cid := e.openConversation()
	e.deps.DB.Model(&models.Listing{}).Where("id = ?", e.listing.ID).Update("status", models.ListingStatusSold)
	e.do("POST", fmt.Sprintf("/api/v1/conversations/%d/offers", cid), map[string]any{"amount": 100}, e.buyer, http.StatusUnprocessableEntity)
	// existing conversation is still found for a sold listing
	e.do("POST", "/api/v1/conversations", map[string]any{"listing_id": e.listing.ID}, e.buyer, http.StatusOK)
}

func TestLazyExpiration(t *testing.T) {
	e := newEnv(t)
	cid := e.openConversation()
	base := fmt.Sprintf("/api/v1/conversations/%d", cid)
	o := e.do("POST", base+"/offers", map[string]any{"amount": 1200}, e.buyer, http.StatusCreated)
	exp, err := time.Parse(time.RFC3339, o["expires_at"].(string))
	if err != nil || exp.Sub(time.Now()) < 47*time.Hour {
		t.Fatalf("expires_at %v", o["expires_at"])
	}
	e.deps.DB.Model(&models.Offer{}).Where("id = ?", id(o)).Update("expires_at", time.Now().UTC().Add(-time.Minute))

	// accepting an overdue offer -> 409 and it becomes expired
	e.do("POST", fmt.Sprintf("/api/v1/offers/%d/accept", id(o)), nil, e.seller, http.StatusConflict)
	var off models.Offer
	e.deps.DB.First(&off, id(o))
	if off.Status != models.OfferStatusExpired {
		t.Fatalf("status %s", off.Status)
	}

	// reading messages expires overdue offers
	o2 := e.do("POST", base+"/offers", map[string]any{"amount": 1300}, e.buyer, http.StatusCreated)
	e.deps.DB.Model(&models.Offer{}).Where("id = ?", id(o2)).Update("expires_at", time.Now().UTC().Add(-time.Minute))
	msgs := e.do("GET", base+"/messages", nil, e.seller, http.StatusOK)["items"].([]any)
	lastOffer := msgs[len(msgs)-1].(map[string]any)["offer"].(map[string]any)
	if lastOffer["status"] != "expired" {
		t.Fatalf("expected expired, got %v", lastOffer["status"])
	}

	// listing conversations expires too
	o3 := e.do("POST", base+"/offers", map[string]any{"amount": 1400}, e.buyer, http.StatusCreated)
	e.deps.DB.Model(&models.Offer{}).Where("id = ?", id(o3)).Update("expires_at", time.Now().UTC().Add(-time.Minute))
	list := e.do("GET", "/api/v1/conversations", nil, e.seller, http.StatusOK)
	lo := list["items"].([]any)[0].(map[string]any)["last_offer"].(map[string]any)
	if lo["status"] != "expired" {
		t.Fatalf("list last_offer %v", lo)
	}
}
