package seed

import (
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/chatcore"
	"sevinde/internal/models"
	"sevinde/internal/notify"
)

// seedConversations creates demo conversations, offers and notifications
// between the demo users, using the same state transitions as the chat
// handlers (internal/chatcore). Idempotent: skipped when any conversation
// already exists.
//
//   - ioana buys radu's iPhone: messages + pending offer from ioana (Cumpăr);
//   - andrei buys ioana's bicycle: offer from andrei, pending counter-offer from
//     ioana ("Contraofertă primită" for andrei, "Ofertă trimisă" for ioana);
//   - mihai buys ioana's table: accepted offer ⇒ conversation and listing reserved;
//   - ana ↔ radu about the Canon camera: messages only;
//   - elena → ioana about the sold espresso machine.
func seedConversations(db *gorm.DB, users map[string]models.User) error {
	var n int64
	if err := db.Model(&models.Conversation{}).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		log.Printf("seed: conversations exist (%d) – skipped", n)
		return nil
	}
	now := time.Now().UTC().Truncate(time.Second)
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	h := time.Hour
	m := time.Minute
	created := 0

	err := db.Transaction(func(tx *gorm.DB) error {
		s := &convSeeder{tx: tx, users: users}

		// 1. ioana → radu, iPhone 13: pending offer from ioana.
		c, err := s.open("SV-4822310", "ioana")
		if err != nil {
			return err
		}
		s.text(c, "ioana", "Bună! Mai este disponibil telefonul? Bateria ține o zi întreagă?", ago(5*h))
		s.text(c, "radu", "Bună, da, e disponibil. Bateria ține lejer o zi cu utilizare normală.", ago(4*h+40*m))
		s.text(c, "ioana", "Super. Aș putea să-l văd mâine seară, în Zorilor?", ago(4*h))
		s.text(c, "radu", "Sigur, oricând după ora 18.", ago(3*h+50*m))
		s.offer(c, "ioana", 1900, false, ago(3*h))
		created++

		// 2. andrei → ioana, bicicleta Pegas: offer 700, pending counter-offer 800 from ioana.
		c, err = s.open("SV-4821093", "andrei")
		if err != nil {
			return err
		}
		s.text(c, "andrei", "Salut! Bicicleta mai e de vânzare? Aș veni s-o testez în weekend.", ago(26*h))
		s.text(c, "ioana", "Salut! Da, e disponibilă. Sâmbătă dimineață e bine?", ago(25*h))
		s.text(c, "andrei", "Perfect, sâmbătă la 10. Ați accepta 700 lei?", ago(24*h))
		first := s.offer(c, "andrei", 700, false, ago(23*h+50*m))
		s.counter(c, first, "ioana", 800, ago(2*h))
		created++

		// 3. mihai → ioana, masa din lemn: accepted offer ⇒ reserved.
		c, err = s.open("SV-4815120", "mihai")
		if err != nil {
			return err
		}
		s.text(c, "mihai", "Bună ziua! Masa se poate demonta pentru transport?", ago(50*h))
		s.text(c, "ioana", "Bună ziua! Da, picioarele se deșurubează și încape într-un break.", ago(49*h))
		o := s.offer(c, "mihai", 900, false, ago(30*h))
		s.accept(c, o, "ioana", ago(29*h))
		s.text(c, "mihai", "Mulțumesc! Trec mâine la 17:00 s-o ridic.", ago(28*h))
		created++

		// 4. ana ↔ radu, Canon AE-1: messages only.
		c, err = s.open("SV-4822047", "ana")
		if err != nil {
			return err
		}
		s.text(c, "ana", "Bună! Aparatul vine și cu husă? L-ați testat recent cu un film?", ago(8*h))
		s.text(c, "radu", "Bună! Da, are husa originală din piele, iar ultimul film l-am developat luna trecută – pozele au ieșit foarte bine.", ago(7*h))
		s.text(c, "ana", "Super, mă mai gândesc și revin până diseară.", ago(6*h+30*m))
		created++

		// 5. elena → ioana, espressorul vândut.
		c, err = s.open("SV-4823013", "elena")
		if err != nil {
			return err
		}
		s.text(c, "elena", "Bună! Espressorul mai este disponibil?", ago(14*24*h))
		s.text(c, "ioana", "Bună! Din păcate s-a vândut chiar ieri. Îmi pare rău!", ago(14*24*h-time.Hour))
		s.text(c, "elena", "Mulțumesc, totul în regulă.", ago(14*24*h-2*time.Hour))
		s.read(c, "ioana", ago(14*24*h-3*time.Hour))
		if s.err == nil {
			s.err = tx.Model(&models.Conversation{}).Where("id = ?", c.ID).
				Update("status", models.ConversationStatusSold).Error
		}
		created++
		if s.err != nil {
			return s.err
		}

		// Extra notifications for ioana (saved-search alerts) and read state:
		// everything older than 20 hours is read, the recent ones stay unread.
		ioana := users["ioana"].ID
		var search models.SavedSearch
		tx.Where("user_id = ? AND query = ?", ioana, "bicicletă").Limit(1).Find(&search)
		alerts := []struct {
			title, body string
			at          time.Time
		}{
			{"Anunțuri noi pentru „bicicletă”", "2 anunțuri noi se potrivesc căutării tale salvate.", ago(1 * h)},
			{"Anunț nou pentru „bicicletă”", "Bicicletă MTB Rockrider ST 520 · 1 150 lei", ago(26 * h)},
		}
		for _, a := range alerts {
			data := map[string]any{"saved_search_id": search.ID, "query": "bicicletă"}
			if err := notify.Create(tx, ioana, models.NotificationTypeSavedSearch, a.title, a.body, data); err != nil {
				return err
			}
			if err := backdateLastNotification(tx, a.at); err != nil {
				return err
			}
		}
		return tx.Model(&models.Notification{}).
			Where("user_id = ? AND created_at < ? AND read_at IS NULL", ioana, ago(20*h)).
			Update("read_at", ago(20*h)).Error
	})
	if err != nil {
		return fmt.Errorf("seed: conversations: %w", err)
	}
	log.Printf("seed: %d conversations", created)
	return nil
}

// convSeeder chains chatcore calls; the first error sticks in err.
type convSeeder struct {
	tx    *gorm.DB
	users map[string]models.User
	err   error
}

func (s *convSeeder) uid(key string) uint { return s.users[key].ID }

// open creates the conversation of buyer about the listing with ref.
func (s *convSeeder) open(ref, buyer string) (*models.Conversation, error) {
	if s.err != nil {
		return nil, s.err
	}
	var l models.Listing
	if err := s.tx.Unscoped().Where("ref = ?", ref).First(&l).Error; err != nil {
		return nil, fmt.Errorf("listing %s: %w", ref, err)
	}
	conv := models.Conversation{ListingID: l.ID, BuyerID: s.uid(buyer), SellerID: l.UserID, Status: models.ConversationStatusOpen}
	if err := s.tx.Create(&conv).Error; err != nil {
		return nil, err
	}
	var full models.Conversation
	err := s.tx.Preload("Listing", func(q *gorm.DB) *gorm.DB { return q.Unscoped() }).
		Preload("Buyer").Preload("Seller").First(&full, conv.ID).Error
	return &full, err
}

// read marks the conversation as read by who (like POST /conversations/:id/read).
func (s *convSeeder) read(c *models.Conversation, who string, at time.Time) {
	if s.err == nil {
		_, s.err = chatcore.MarkRead(s.tx, c, s.uid(who), at)
	}
}

// text sends a text message; the sender first reads what they received.
func (s *convSeeder) text(c *models.Conversation, from, text string, at time.Time) {
	s.read(c, from, at.Add(-time.Minute))
	if s.err != nil {
		return
	}
	if _, s.err = chatcore.SendText(s.tx, c, s.uid(from), text, at); s.err == nil {
		s.err = backdateLastNotification(s.tx, at)
	}
}

// offer places a pending offer from `from` to the other participant.
func (s *convSeeder) offer(c *models.Conversation, from string, amount float64, counter bool, at time.Time) *models.Offer {
	s.read(c, from, at.Add(-time.Minute))
	if s.err != nil {
		return nil
	}
	fromID := s.uid(from)
	o, _, err := chatcore.PlaceOffer(s.tx, c, fromID, chatcore.OtherParticipant(c, fromID), amount, counter, at)
	if s.err = err; err == nil {
		s.err = backdateLastNotification(s.tx, at)
	}
	return o
}

// counter answers offer o with a counter-offer from its recipient.
func (s *convSeeder) counter(c *models.Conversation, o *models.Offer, from string, amount float64, at time.Time) {
	if s.err != nil {
		return
	}
	if _, s.err = chatcore.ClaimOffer(s.tx, o, models.OfferStatusCountered); s.err == nil {
		s.offer(c, from, amount, true, at)
	}
}

// accept accepts offer o as its recipient (conversation + listing reserved).
func (s *convSeeder) accept(c *models.Conversation, o *models.Offer, by string, at time.Time) {
	s.read(c, by, at.Add(-time.Minute))
	if s.err != nil {
		return
	}
	if _, s.err = chatcore.ClaimOffer(s.tx, o, models.OfferStatusAccepted); s.err != nil {
		return
	}
	msg := models.Message{CreatedAt: at, UpdatedAt: at}
	if s.err = chatcore.ApplyAccepted(s.tx, c, o, s.uid(by), &msg); s.err == nil {
		s.err = backdateLastNotification(s.tx, at)
	}
}

// backdateLastNotification sets created_at of the newest notification (the
// one chatcore/notify just created) to at.
func backdateLastNotification(tx *gorm.DB, at time.Time) error {
	var last models.Notification
	if err := tx.Order("id DESC").Limit(1).Find(&last).Error; err != nil || last.ID == 0 {
		return err
	}
	return tx.Model(&models.Notification{}).Where("id = ?", last.ID).
		UpdateColumns(map[string]any{"created_at": at, "updated_at": at}).Error
}
