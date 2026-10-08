// Package jobs contains periodic background jobs. RunExpiry expires overdue
// listings and warns owners before expiration; cmd/server runs it at start
// and then every EXPIRY_JOB_INTERVAL (Start).
package jobs

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/models"
	"sevinde/internal/notify"
)

// WarnBefore is how long before expires_at the owner is warned.
const WarnBefore = 3 * 24 * time.Hour

// RunExpiry runs the expiry job now (see RunExpiryAt).
func RunExpiry(db *gorm.DB) (expired, warned int, err error) {
	return RunExpiryAt(db, time.Now().UTC())
}

// RunExpiryAt expires the active listings whose expires_at < now (status →
// expired + "listing" notification) and warns the owners of the active
// listings expiring within WarnBefore ("expiră în N zile" notification,
// expiry_notified_at = now). A warning is sent once per expires_at value: a
// listing renewed later (new expires_at) is warned again.
func RunExpiryAt(db *gorm.DB, now time.Time) (expired, warned int, err error) {
	now = now.UTC()
	if expired, err = ExpireDue(db, now); err != nil {
		return expired, 0, err
	}
	warned, err = WarnExpiring(db, now)
	return expired, warned, err
}

type expiryRow struct {
	ID               uint
	UserID           uint
	Title            string
	ExpiresAt        *time.Time
	ExpiryNotifiedAt *time.Time
}

// ExpireDue marks active listings with expires_at < now as expired and
// notifies each owner. Safe to call concurrently (also used lazily by
// search.ExpireDue): a listing is notified only by the call that changed it.
func ExpireDue(db *gorm.DB, now time.Time) (int, error) {
	var rows []expiryRow
	if err := db.Model(&models.Listing{}).Select("id, user_id, title, expires_at").
		Where("status = ? AND expires_at IS NOT NULL AND expires_at < ?", models.ListingStatusActive, now).
		Order("id").Find(&rows).Error; err != nil {
		return 0, fmt.Errorf("jobs: select expired: %w", err)
	}
	n := 0
	for _, r := range rows {
		err := db.Transaction(func(tx *gorm.DB) error {
			res := tx.Model(&models.Listing{}).Where("id = ? AND status = ?", r.ID, models.ListingStatusActive).
				UpdateColumns(map[string]any{"status": models.ListingStatusExpired, "updated_at": now})
			if res.Error != nil || res.RowsAffected == 0 {
				return res.Error
			}
			n++
			return notify.Create(tx, r.UserID, models.NotificationTypeListing,
				"Anunțul «"+r.Title+"» a expirat",
				"Îl poți reactiva din Anunțurile mele.",
				map[string]any{"listing_id": r.ID, "event": "expired"})
		})
		if err != nil {
			return n, fmt.Errorf("jobs: expire listing %d: %w", r.ID, err)
		}
	}
	return n, nil
}

// WarnExpiring notifies the owners of active listings expiring within
// WarnBefore that were not yet warned for their current expires_at.
func WarnExpiring(db *gorm.DB, now time.Time) (int, error) {
	var rows []expiryRow
	if err := db.Model(&models.Listing{}).Select("id, user_id, title, expires_at, expiry_notified_at").
		Where("status = ? AND expires_at IS NOT NULL AND expires_at >= ? AND expires_at <= ?",
			models.ListingStatusActive, now, now.Add(WarnBefore)).
		Order("id").Find(&rows).Error; err != nil {
		return 0, fmt.Errorf("jobs: select expiring: %w", err)
	}
	n := 0
	for _, r := range rows {
		// Already warned for this expires_at (the warning was sent inside its window).
		if r.ExpiryNotifiedAt != nil && !r.ExpiryNotifiedAt.Before(r.ExpiresAt.Add(-WarnBefore)) {
			continue
		}
		days := DaysLeft(*r.ExpiresAt, now)
		err := db.Transaction(func(tx *gorm.DB) error {
			q := tx.Model(&models.Listing{}).Where("id = ? AND status = ?", r.ID, models.ListingStatusActive)
			if r.ExpiryNotifiedAt == nil {
				q = q.Where("expiry_notified_at IS NULL")
			} else {
				q = q.Where("expiry_notified_at = ?", *r.ExpiryNotifiedAt)
			}
			res := q.UpdateColumn("expiry_notified_at", now)
			if res.Error != nil || res.RowsAffected == 0 {
				return res.Error
			}
			n++
			return notify.Create(tx, r.UserID, models.NotificationTypeListing,
				"Anunțul «"+r.Title+"» expiră în "+DaysLabel(days),
				"După expirare îl poți reactiva din Anunțurile mele.",
				map[string]any{"listing_id": r.ID, "event": "expiring", "days": days})
		})
		if err != nil {
			return n, fmt.Errorf("jobs: warn listing %d: %w", r.ID, err)
		}
	}
	return n, nil
}

// DaysLeft returns the whole days (rounded up, min 1) until expiresAt.
func DaysLeft(expiresAt, now time.Time) int {
	d := int(math.Ceil(expiresAt.Sub(now).Hours() / 24))
	if d < 1 {
		d = 1
	}
	return d
}

// DaysLabel is "1 zi" / "N zile".
func DaysLabel(n int) string {
	if n == 1 {
		return "1 zi"
	}
	return fmt.Sprintf("%d zile", n)
}

// Start runs RunExpiry once immediately and then every interval until ctx is
// cancelled. interval <= 0 disables the job. The returned channel is closed
// when the goroutine has stopped.
func Start(ctx context.Context, db *gorm.DB, interval time.Duration) <-chan struct{} {
	done := make(chan struct{})
	if interval <= 0 {
		close(done)
		return done
	}
	run := func() {
		expired, warned, err := RunExpiry(db.WithContext(ctx))
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("jobs: expiry: %v", err)
			}
			return
		}
		if expired > 0 || warned > 0 {
			log.Printf("jobs: expiry: %d expired, %d warned", expired, warned)
		}
	}
	go func() {
		defer close(done)
		run()
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				run()
			}
		}
	}()
	return done
}
