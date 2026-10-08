package serialize

import (
	"sort"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/geo"
	"sevinde/internal/models"
)

// ListDescriptionMax is the description length in list responses.
const ListDescriptionMax = 160

// Category returns {id,name,slug,parent_id}.
func Category(c *models.Category) gin.H {
	if c == nil || c.ID == 0 {
		return nil
	}
	return gin.H{"id": c.ID, "name": c.Name, "slug": c.Slug, "parent_id": c.ParentID}
}

// SortedImages returns the images ordered by sort_order, id.
func SortedImages(imgs []models.ListingImage) []models.ListingImage {
	out := append([]models.ListingImage(nil), imgs...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Image returns {id,url,sort_order,width,height} with an absolute url.
func Image(img *models.ListingImage) gin.H {
	return gin.H{"id": img.ID, "url": AbsURL(img.URL), "sort_order": img.SortOrder, "width": img.Width, "height": img.Height}
}

// CoverURL returns the absolute URL of the first image ("" if none).
func CoverURL(l *models.Listing) string {
	imgs := SortedImages(l.Images)
	if len(imgs) == 0 {
		return ""
	}
	return AbsURL(imgs[0].URL)
}

// Listing serializes a listing (SPEC §3). Preload: Images, Specs, Category,
// User. viewerID = 0 for anonymous (then is_favorite is omitted); favSet holds
// the viewer's favorite listing ids (may be nil); distanceKm is optional.
// The seller is serialized without stats – use ListingWithSellerStats or set
// h["seller"] yourself when stats are needed.
func Listing(l *models.Listing, viewerID uint, favSet map[uint]bool, distanceKm *float64) gin.H {
	imgs := SortedImages(l.Images)
	images := make([]gin.H, 0, len(imgs))
	for i := range imgs {
		images = append(images, Image(&imgs[i]))
	}
	specsSrc := append([]models.ListingSpec(nil), l.Specs...)
	sort.SliceStable(specsSrc, func(i, j int) bool {
		if specsSrc[i].SortOrder != specsSrc[j].SortOrder {
			return specsSrc[i].SortOrder < specsSrc[j].SortOrder
		}
		return specsSrc[i].ID < specsSrc[j].ID
	})
	specs := make([]gin.H, 0, len(specsSrc))
	for _, s := range specsSrc {
		specs = append(specs, gin.H{"key": s.Key, "value": s.Value})
	}
	h := gin.H{
		"id":              l.ID,
		"ref":             l.Ref,
		"title":           l.Title,
		"description":     l.Description,
		"price":           l.Price,
		"currency":        l.Currency,
		"price_label":     PriceLabel(l.Price, l.Currency),
		"condition":       l.Condition,
		"accepts_offers":  l.AcceptsOffers,
		"status":          l.Status,
		"category":        Category(&l.Category),
		"category_id":     l.CategoryID,
		"city":            l.City,
		"area":            l.Area,
		"lat":             l.Lat,
		"lng":             l.Lng,
		"views_count":     l.ViewsCount,
		"favorites_count": l.FavoritesCount,
		"is_promoted":     l.IsPromoted,
		"images":          images,
		"cover_url":       CoverURL(l),
		"specs":           specs,
		"seller":          nil,
		"user_id":         l.UserID,
		"buyer_id":        l.BuyerID,
		"published_at":    TimePtr(l.PublishedAt),
		"expires_at":      TimePtr(l.ExpiresAt),
		"created_at":      Time(l.CreatedAt),
		"updated_at":      Time(l.UpdatedAt),
	}
	if l.User.ID != 0 {
		h["seller"] = User(&l.User, nil)
	}
	if distanceKm != nil {
		h["distance_km"] = geo.RoundKm(*distanceKm)
	}
	if viewerID != 0 {
		h["is_favorite"] = favSet[l.ID]
	}
	return h
}

// ListingSummary is Listing with the description truncated to 160 chars
// (use it for list endpoints).
func ListingSummary(l *models.Listing, viewerID uint, favSet map[uint]bool, distanceKm *float64) gin.H {
	h := Listing(l, viewerID, favSet, distanceKm)
	h["description"] = Truncate(l.Description, ListDescriptionMax)
	return h
}

// ListingWithSellerStats is Listing plus seller stats (one extra set of queries).
func ListingWithSellerStats(db *gorm.DB, l *models.Listing, viewerID uint, favSet map[uint]bool, distanceKm *float64) gin.H {
	h := Listing(l, viewerID, favSet, distanceKm)
	if l.User.ID != 0 {
		st := LoadUserStats(db, l.User.ID)
		h["seller"] = User(&l.User, &st)
	}
	return h
}

// ListingShort is the compact listing used in conversations/transactions:
// {id,title,price,price_label,currency,image_url,status}. Preload Images.
func ListingShort(l *models.Listing) gin.H {
	if l == nil || l.ID == 0 {
		return nil
	}
	return gin.H{
		"id":          l.ID,
		"title":       l.Title,
		"price":       l.Price,
		"price_label": PriceLabel(l.Price, l.Currency),
		"currency":    l.Currency,
		"image_url":   CoverURL(l),
		"status":      l.Status,
		"ref":         l.Ref,
		"user_id":     l.UserID,
	}
}

// FavoriteSet loads the listing ids the user has favorited among ids
// (all favorites when ids is empty). Returns an empty map for userID 0.
func FavoriteSet(db *gorm.DB, userID uint, ids []uint) map[uint]bool {
	set := map[uint]bool{}
	if userID == 0 {
		return set
	}
	q := db.Model(&models.Favorite{}).Where("user_id = ?", userID)
	if len(ids) > 0 {
		q = q.Where("listing_id IN ?", ids)
	}
	var favs []uint
	q.Pluck("listing_id", &favs)
	for _, id := range favs {
		set[id] = true
	}
	return set
}
