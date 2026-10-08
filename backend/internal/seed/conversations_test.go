package seed

import (
	"path/filepath"
	"testing"

	"sevinde/internal/config"
	"sevinde/internal/db"
	"sevinde/internal/models"
)

func TestSeedConversations(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{DBDriver: "sqlite", DBDSN: filepath.Join(dir, "seed.db"), UploadDir: filepath.Join(dir, "uploads"),
		PublicBaseURL: "http://localhost:8080"}
	gdb, err := db.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(gdb); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ { // idempotent
		if err := Run(gdb, cfg); err != nil {
			t.Fatal(err)
		}
	}
	var convs, offers, msgs int64
	gdb.Model(&models.Conversation{}).Count(&convs)
	gdb.Model(&models.Offer{}).Count(&offers)
	gdb.Model(&models.Message{}).Count(&msgs)
	if convs != 5 || offers != 4 || msgs < 20 {
		t.Fatalf("convs=%d offers=%d msgs=%d", convs, offers, msgs)
	}
	user := func(email string) models.User {
		var u models.User
		if err := gdb.Where("email = ?", email).First(&u).Error; err != nil {
			t.Fatal(err)
		}
		return u
	}
	ioana, andrei, mihai, radu := user("ioana@sevinde.ro"), user("andrei@sevinde.ro"), user("mihai@sevinde.ro"), user("radu@sevinde.ro")
	listing := func(ref string) models.Listing {
		var l models.Listing
		if err := gdb.Unscoped().Where("ref = ?", ref).First(&l).Error; err != nil {
			t.Fatal(err)
		}
		return l
	}
	conv := func(ref string, buyer uint) models.Conversation {
		var c models.Conversation
		if err := gdb.Where("listing_id = ? AND buyer_id = ?", listing(ref).ID, buyer).First(&c).Error; err != nil {
			t.Fatalf("conversation %s: %v", ref, err)
		}
		if c.LastMessageAt == nil || c.LastMessagePreview == "" {
			t.Fatalf("conversation %s without last message: %+v", ref, c)
		}
		return c
	}

	// 1. ioana's pending offer to radu; radu has 1 unread (the offer).
	c := conv("SV-4822310", ioana.ID)
	var o models.Offer
	gdb.Where("conversation_id = ?", c.ID).Order("id DESC").First(&o)
	if o.FromUserID != ioana.ID || o.ToUserID != radu.ID || o.Status != models.OfferStatusPending || c.SellerUnread != 1 || c.BuyerUnread != 0 {
		t.Fatalf("conv1 = %+v offer = %+v", c, o)
	}
	// 2. pending counter-offer from ioana to andrei.
	c = conv("SV-4821093", andrei.ID)
	var os []models.Offer
	gdb.Where("conversation_id = ?", c.ID).Order("id").Find(&os)
	if len(os) != 2 || os[0].Status != models.OfferStatusCountered || os[1].Status != models.OfferStatusPending ||
		os[1].FromUserID != ioana.ID || os[1].Amount != 800 || c.BuyerUnread != 1 {
		t.Fatalf("conv2 = %+v offers = %+v", c, os)
	}
	var m models.Message
	gdb.Where("conversation_id = ?", c.ID).Order("id DESC").First(&m)
	if m.Type != models.MessageTypeOffer || m.Text != "Contraofertă: 800 lei" {
		t.Fatalf("last message = %+v", m)
	}
	// 3. accepted ⇒ conversation and listing reserved for mihai.
	c = conv("SV-4815120", mihai.ID)
	l := listing("SV-4815120")
	if c.Status != models.ConversationStatusReserved || l.Status != models.ListingStatusReserved || l.BuyerID == nil || *l.BuyerID != mihai.ID {
		t.Fatalf("conv3 = %+v listing = %+v", c, l)
	}
	var sys int64
	gdb.Model(&models.Message{}).Where("conversation_id = ? AND type = ? AND text = ?", c.ID, models.MessageTypeSystem, "Ofertă acceptată · 900 lei").Count(&sys)
	if sys != 1 {
		t.Fatal("missing system message")
	}
	// 5. sold conversation with elena.
	var sold models.Conversation
	gdb.Where("status = ?", models.ConversationStatusSold).First(&sold)
	if sold.SellerID != ioana.ID || sold.LastMessagePreview != "Mulțumesc, totul în regulă." {
		t.Fatalf("conv5 = %+v", sold)
	}
	// Notifications for ioana: offer, message and saved_search, some unread, some read.
	for _, typ := range []string{models.NotificationTypeOffer, models.NotificationTypeMessage, models.NotificationTypeSavedSearch} {
		var n int64
		gdb.Model(&models.Notification{}).Where("user_id = ? AND type = ?", ioana.ID, typ).Count(&n)
		if n == 0 {
			t.Errorf("no %s notification for ioana", typ)
		}
	}
	var unread, read int64
	gdb.Model(&models.Notification{}).Where("user_id = ? AND read_at IS NULL", ioana.ID).Count(&unread)
	gdb.Model(&models.Notification{}).Where("user_id = ? AND read_at IS NOT NULL", ioana.ID).Count(&read)
	if unread == 0 || read == 0 {
		t.Fatalf("ioana notifications unread=%d read=%d", unread, read)
	}
}
