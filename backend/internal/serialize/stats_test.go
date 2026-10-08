package serialize_test

import (
	"testing"
	"time"

	"sevinde/internal/models"
	"sevinde/internal/serialize"
	"sevinde/internal/testutil"
)

func TestLoadUserStats(t *testing.T) {
	db := testutil.NewTestDB(t)
	seller := models.User{Email: "s@x.ro", Name: "Seller", PasswordHash: "x"}
	buyer := models.User{Email: "b@x.ro", Name: "Buyer", PasswordHash: "x"}
	db.Create(&seller)
	db.Create(&buyer)

	if st := serialize.LoadUserStats(db, seller.ID); st.ResponseTimeLabel != "–" || st.ActiveListings != 0 {
		t.Fatalf("empty stats = %+v", st)
	}

	cat := models.Category{Name: "C", Slug: "c", IsActive: true}
	db.Create(&cat)
	l1 := models.Listing{UserID: seller.ID, CategoryID: cat.ID, Title: "Anunț activ de test", Description: "x", Status: models.ListingStatusActive, Ref: "SV-1"}
	l2 := models.Listing{UserID: seller.ID, CategoryID: cat.ID, Title: "Anunț vândut de test", Description: "x", Status: models.ListingStatusSold, Ref: "SV-2"}
	db.Create(&l1)
	db.Create(&l2)
	db.Create(&models.Review{ReviewerID: buyer.ID, SellerID: seller.ID, ListingID: &l2.ID, Rating: 5})
	db.Create(&models.Review{ReviewerID: buyer.ID, SellerID: seller.ID, Rating: 4})

	conv := models.Conversation{ListingID: l1.ID, BuyerID: buyer.ID, SellerID: seller.ID}
	db.Create(&conv)
	t0 := time.Now().UTC().Add(-10 * time.Hour)
	db.Create(&models.Message{ConversationID: conv.ID, SenderID: &buyer.ID, Type: "text", Text: "Bună", CreatedAt: t0})
	db.Create(&models.Message{ConversationID: conv.ID, SenderID: &buyer.ID, Type: "text", Text: "Mai e?", CreatedAt: t0.Add(time.Hour)})
	db.Create(&models.Message{ConversationID: conv.ID, SenderID: &seller.ID, Type: "text", Text: "Da", CreatedAt: t0.Add(3 * time.Hour)})

	st := serialize.LoadUserStats(db, seller.ID)
	if st.ActiveListings != 1 || st.Sold != 1 || st.ReviewsCount != 2 || st.Rating != 4.5 {
		t.Fatalf("stats = %+v", st)
	}
	if st.ResponseTimeLabel != "~3 ore" {
		t.Fatalf("response label = %q", st.ResponseTimeLabel)
	}
}
