package serialize

import (
	"math"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/models"
)

// UserStats are the public seller statistics.
type UserStats struct {
	ActiveListings    int64   `json:"active_listings"`
	Sold              int64   `json:"sold"`
	Rating            float64 `json:"rating"` // average, 1 decimal, 0 if no reviews
	ReviewsCount      int64   `json:"reviews_count"`
	ResponseTimeLabel string  `json:"response_time_label"` // "~1 oră", "–" if unknown
}

// NoResponseTime is the label used when there is not enough data.
const NoResponseTime = "–"

// ToMap converts stats to gin.H.
func (s UserStats) ToMap() gin.H {
	return gin.H{
		"active_listings":     s.ActiveListings,
		"sold":                s.Sold,
		"rating":              s.Rating,
		"reviews_count":       s.ReviewsCount,
		"response_time_label": s.ResponseTimeLabel,
	}
}

// User is the public user object. When stats is nil, zeroed stats are emitted
// (response_time_label "–") so clients can rely on the key being present.
func User(u *models.User, stats *UserStats) gin.H {
	if u == nil {
		return nil
	}
	s := UserStats{ResponseTimeLabel: NoResponseTime}
	if stats != nil {
		s = *stats
	}
	return gin.H{
		"id":             u.ID,
		"name":           u.Name,
		"avatar_url":     AbsURL(u.AvatarURL),
		"city":           u.City,
		"created_at":     Time(u.CreatedAt),
		"email_verified": u.EmailVerified,
		"phone_verified": u.PhoneVerified,
		"stats":          s.ToMap(),
	}
}

// UserPrivate is the /auth/me object: User + email, phone, role, status, bio,
// lat, lng, last_login_at. Stats are zeroed; set h["stats"] if needed.
func UserPrivate(u *models.User) gin.H {
	h := User(u, nil)
	if h == nil {
		return nil
	}
	h["email"] = u.Email
	h["phone"] = u.Phone
	h["role"] = u.Role
	h["status"] = u.Status
	h["bio"] = u.Bio
	h["lat"] = u.Lat
	h["lng"] = u.Lng
	h["last_login_at"] = TimePtr(u.LastLoginAt)
	return h
}

// LoadUserStats computes the statistics of userID with a few queries.
// Response time = average hours between the buyer's first message and the
// seller's first reply, over the seller's 100 most recent conversations.
func LoadUserStats(db *gorm.DB, userID uint) UserStats {
	s := UserStats{ResponseTimeLabel: NoResponseTime}
	db.Model(&models.Listing{}).Where("user_id = ? AND status = ?", userID, models.ListingStatusActive).Count(&s.ActiveListings)
	db.Model(&models.Listing{}).Where("user_id = ? AND status = ?", userID, models.ListingStatusSold).Count(&s.Sold)

	var agg struct {
		Avg float64
		Cnt int64
	}
	db.Model(&models.Review{}).Select("COALESCE(AVG(rating), 0) AS avg, COUNT(*) AS cnt").
		Where("seller_id = ?", userID).Scan(&agg)
	s.Rating = math.Round(agg.Avg*10) / 10
	s.ReviewsCount = agg.Cnt

	if h, ok := responseHours(db, userID); ok {
		s.ResponseTimeLabel = ResponseTimeLabel(h)
	}
	return s
}

func responseHours(db *gorm.DB, sellerID uint) (float64, bool) {
	var convIDs []uint
	db.Model(&models.Conversation{}).Where("seller_id = ?", sellerID).
		Order("id DESC").Limit(100).Pluck("id", &convIDs)
	if len(convIDs) == 0 {
		return 0, false
	}
	type row struct {
		ConversationID uint
		SenderID       *uint
		CreatedAt      time.Time
	}
	var rows []row
	db.Model(&models.Message{}).Select("conversation_id, sender_id, created_at").
		Where("conversation_id IN ? AND sender_id IS NOT NULL", convIDs).
		Order("conversation_id, id").Scan(&rows)
	type state struct {
		buyerAt *time.Time
		done    bool
	}
	states := map[uint]*state{}
	var total float64
	var n int
	for i := range rows {
		r := rows[i]
		st := states[r.ConversationID]
		if st == nil {
			st = &state{}
			states[r.ConversationID] = st
		}
		if st.done {
			continue
		}
		isSeller := *r.SenderID == sellerID
		if !isSeller && st.buyerAt == nil {
			t := r.CreatedAt
			st.buyerAt = &t
		} else if isSeller && st.buyerAt != nil {
			total += r.CreatedAt.Sub(*st.buyerAt).Hours()
			n++
			st.done = true
		}
	}
	if n == 0 {
		return 0, false
	}
	return total / float64(n), true
}

// ResponseTimeLabel converts average hours to "< 1 oră", "~1 oră", "~3 ore",
// "~20 de ore", "~1 zi", "~2 zile".
func ResponseTimeLabel(hours float64) string {
	if hours < 1 {
		return "< 1 oră"
	}
	if hours < 24 {
		h := int(math.Round(hours))
		if h >= 24 {
			return "~1 zi"
		}
		switch {
		case h == 1:
			return "~1 oră"
		case h < 20:
			return "~" + strconv.Itoa(h) + " ore"
		default:
			return "~" + strconv.Itoa(h) + " de ore"
		}
	}
	d := int(math.Round(hours / 24))
	if d <= 1 {
		return "~1 zi"
	}
	if d < 20 {
		return "~" + strconv.Itoa(d) + " zile"
	}
	return "~" + strconv.Itoa(d) + " de zile"
}
