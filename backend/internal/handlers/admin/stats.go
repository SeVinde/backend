package admin

import (
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"sevinde/internal/httpx"
	"sevinde/internal/models"
)

// Dashboard sizes.
const (
	TopCategoriesLimit = 8
	LatestLimit        = 8
	DefaultSeriesDays  = 30
	MaxSeriesDays      = 365
)

func (h *handler) statsOverview(c *gin.Context) {
	db := h.db(c)
	weekAgo := time.Now().UTC().Add(-7 * 24 * time.Hour)
	count := func(model any, where string, args ...any) int64 {
		var n int64
		q := db.Model(model)
		if where != "" {
			q = q.Where(where, args...)
		}
		q.Count(&n)
		return n
	}
	var volume float64
	db.Model(&models.Transaction{}).Select("COALESCE(SUM(amount), 0)").Scan(&volume)
	var views int64
	db.Model(&models.Listing{}).Select("COALESCE(SUM(views_count), 0)").Scan(&views)

	out := gin.H{
		"users_total":         count(&models.User{}, ""),
		"users_new_7d":        count(&models.User{}, "created_at >= ?", weekAgo),
		"listings_total":      count(&models.Listing{}, ""),
		"listings_active":     count(&models.Listing{}, "status = ?", models.ListingStatusActive),
		"listings_new_7d":     count(&models.Listing{}, "created_at >= ?", weekAgo),
		"listings_sold":       count(&models.Listing{}, "status = ?", models.ListingStatusSold),
		"listings_pending":    count(&models.Listing{}, "status = ?", models.ListingStatusPending),
		"conversations_total": count(&models.Conversation{}, ""),
		"messages_total":      count(&models.Message{}, ""),
		"offers_total":        count(&models.Offer{}, ""),
		"offers_accepted":     count(&models.Offer{}, "status = ?", models.OfferStatusAccepted),
		"reports_open":        count(&models.Report{}, "status = ?", models.ReportStatusOpen),
		"reviews_total":       count(&models.Review{}, ""),
		"transactions_total":  count(&models.Transaction{}, ""),
		"transactions_volume": volume,
		"views_total":         views,
		"top_categories":      h.topCategories(c),
	}

	var latestListings []models.Listing
	db.Order("created_at DESC, id DESC").Limit(LatestLimit).Find(&latestListings)
	out["latest_listings"] = h.rows(c, registry["listings"], &latestListings)
	var latestUsers []models.User
	db.Order("created_at DESC, id DESC").Limit(LatestLimit).Find(&latestUsers)
	out["latest_users"] = h.rows(c, registry["users"], &latestUsers)

	httpx.OK(c, http.StatusOK, out)
}

type categoryCount struct {
	CategoryID uint   `json:"category_id"`
	Category   string `json:"category"`
	Slug       string `json:"slug"`
	Count      int64  `json:"count"`
}

// topCategories counts active listings per root category.
func (h *handler) topCategories(c *gin.Context) []categoryCount {
	db := h.db(c)
	var cats []models.Category
	db.Find(&cats)
	byID := make(map[uint]*models.Category, len(cats))
	for i := range cats {
		byID[cats[i].ID] = &cats[i]
	}
	root := func(id uint) *models.Category {
		cat := byID[id]
		for depth := 0; cat != nil && cat.ParentID != nil && depth < 32; depth++ {
			p := byID[*cat.ParentID]
			if p == nil {
				break
			}
			cat = p
		}
		return cat
	}

	var counts []struct {
		CategoryID uint
		N          int64
	}
	db.Model(&models.Listing{}).Select("category_id, COUNT(*) AS n").
		Where("status = ?", models.ListingStatusActive).Group("category_id").Scan(&counts)
	agg := map[uint]*categoryCount{}
	for _, cn := range counts {
		r := root(cn.CategoryID)
		if r == nil {
			continue
		}
		if agg[r.ID] == nil {
			agg[r.ID] = &categoryCount{CategoryID: r.ID, Category: r.Name, Slug: r.Slug}
		}
		agg[r.ID].Count += cn.N
	}
	out := make([]categoryCount, 0, len(agg))
	for _, v := range agg {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Category < out[j].Category
	})
	if len(out) > TopCategoriesLimit {
		out = out[:TopCategoriesLimit]
	}
	return out
}

// seriesModels maps the timeseries metrics to their models.
var seriesModels = map[string]func() any{
	"users":        func() any { return &models.User{} },
	"listings":     func() any { return &models.Listing{} },
	"messages":     func() any { return &models.Message{} },
	"offers":       func() any { return &models.Offer{} },
	"transactions": func() any { return &models.Transaction{} },
	"views":        func() any { return &models.Listing{} },
}

// statsTimeseries returns one point per day (UTC) for the last `days` days,
// today included. Grouping is done in Go (portable SQLite/Postgres).
// metric=views sums views_count of the listings created on each day.
func (h *handler) statsTimeseries(c *gin.Context) {
	metric := c.DefaultQuery("metric", "users")
	newModel, ok := seriesModels[metric]
	if !ok {
		httpx.ValidationError(c, map[string]string{"metric": "Metrică invalidă (users|listings|messages|offers|transactions|views)"})
		return
	}
	days := DefaultSeriesDays
	if s := c.Query("days"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > MaxSeriesDays {
			httpx.ValidationError(c, map[string]string{"days": "Numărul de zile trebuie să fie între 1 și 365"})
			return
		}
		days = n
	}
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	from := today.AddDate(0, 0, -(days - 1))

	var rows []struct {
		CreatedAt  time.Time
		ViewsCount int64
	}
	sel := "created_at"
	if metric == "views" {
		sel = "created_at, views_count"
	}
	if err := h.db(c).Model(newModel()).Select(sel).Where("created_at >= ?", from).Scan(&rows).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	byDay := map[string]int64{}
	var total int64
	for _, r := range rows {
		v := int64(1)
		if metric == "views" {
			v = r.ViewsCount
		}
		byDay[r.CreatedAt.UTC().Format("2006-01-02")] += v
		total += v
	}
	points := make([]gin.H, 0, days)
	for d := from; !d.After(today); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		points = append(points, gin.H{"date": key, "value": byDay[key]})
	}
	httpx.OK(c, http.StatusOK, gin.H{"metric": metric, "days": days, "total": total, "points": points})
}
