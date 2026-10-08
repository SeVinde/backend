package listings

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/auth"
	"sevinde/internal/geo"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
	"sevinde/internal/search"
	"sevinde/internal/serialize"
)

// Validation limits.
const (
	TitleMin       = 16
	TitleMax       = 80
	DescriptionMin = 20
	DescriptionMax = 5000
	PriceMax       = 1e9
	MaxSpecs       = 30
)

type specInput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// listingInput is the body of POST /listings and PUT /listings/:id. Every
// field is optional in PUT (only sent fields change; specs are replaced when
// sent).
type listingInput struct {
	Title         *string      `json:"title"`
	Description   *string      `json:"description"`
	CategoryID    *uint        `json:"category_id"`
	Price         *float64     `json:"price"`
	Currency      *string      `json:"currency"`
	Condition     *string      `json:"condition"`
	AcceptsOffers *bool        `json:"accepts_offers"`
	City          *string      `json:"city"`
	Area          *string      `json:"area"`
	Lat           *float64     `json:"lat"`
	Lng           *float64     `json:"lng"`
	Specs         *[]specInput `json:"specs"`
	CaptchaToken  string       `json:"captcha_token"`
	Status        *string      `json:"status"`
}

// apply copies the sent fields into l and validates the result. Returns the
// cleaned specs (nil when not sent) and field errors.
func (h *handler) apply(db *gorm.DB, in *listingInput, l *models.Listing, creating bool) ([]models.ListingSpec, map[string]string) {
	errs := map[string]string{}
	if in.Title != nil {
		l.Title = strings.Join(strings.Fields(*in.Title), " ")
	}
	if in.Description != nil {
		l.Description = strings.TrimSpace(*in.Description)
	}
	if in.CategoryID != nil {
		l.CategoryID = *in.CategoryID
	}
	if in.Price != nil {
		l.Price = *in.Price
	}
	if in.Currency != nil {
		l.Currency = strings.ToUpper(strings.TrimSpace(*in.Currency))
	}
	if in.Condition != nil {
		l.Condition = strings.TrimSpace(*in.Condition)
	}
	if in.AcceptsOffers != nil {
		l.AcceptsOffers = *in.AcceptsOffers
	}
	if in.Area != nil {
		l.Area = strings.TrimSpace(*in.Area)
	}
	cityChanged := false
	if in.City != nil {
		city := search.CanonicalCity(*in.City)
		cityChanged = city != l.City
		l.City = city
	}

	if n := utf8.RuneCountInString(l.Title); n < TitleMin {
		errs["title"] = fmt.Sprintf("Titlul trebuie să aibă minim %d caractere", TitleMin)
	} else if n > TitleMax {
		errs["title"] = fmt.Sprintf("Titlul poate avea maxim %d de caractere", TitleMax)
	}
	if n := utf8.RuneCountInString(l.Description); n < DescriptionMin {
		errs["description"] = fmt.Sprintf("Descrierea trebuie să aibă minim %d de caractere", DescriptionMin)
	} else if n > DescriptionMax {
		errs["description"] = fmt.Sprintf("Descrierea poate avea maxim %d de caractere", DescriptionMax)
	}
	if creating && in.Price == nil {
		errs["price"] = "Prețul este obligatoriu"
	} else if l.Price < 0 {
		errs["price"] = "Prețul nu poate fi negativ"
	} else if l.Price > PriceMax {
		errs["price"] = "Preț prea mare"
	}
	if l.Currency == "" {
		l.Currency = models.CurrencyRON
	}
	if !models.In(l.Currency, models.Currencies) {
		errs["currency"] = "Monedă invalidă (RON sau EUR)"
	}
	if !models.In(l.Condition, models.Conditions) {
		errs["condition"] = "Alege starea produsului (new, like_new, used)"
	}
	if l.CategoryID == 0 {
		errs["category_id"] = "Alege o categorie"
	} else if in.CategoryID != nil {
		var cat models.Category
		if err := db.First(&cat, l.CategoryID).Error; err != nil || !cat.IsActive {
			errs["category_id"] = "Categoria nu există"
		} else {
			l.Category = cat
		}
	}
	if utf8.RuneCountInString(l.Area) > 100 {
		errs["area"] = "Maxim 100 de caractere"
	}

	// Location: explicit lat/lng, else the city's coordinates.
	if (in.Lat == nil) != (in.Lng == nil) {
		errs["lat"] = "Trimite atât lat cât și lng"
	}
	switch {
	case in.Lat != nil && in.Lng != nil:
		if *in.Lat < -90 || *in.Lat > 90 || *in.Lng < -180 || *in.Lng > 180 || (*in.Lat == 0 && *in.Lng == 0) {
			errs["lat"] = "Coordonate invalide"
		}
		l.Lat, l.Lng = *in.Lat, *in.Lng
	case creating || cityChanged:
		if c, ok := geo.FindCity(l.City); ok {
			l.Lat, l.Lng = c.Lat, c.Lng
		} else if _, has := errs["lat"]; !has {
			l.Lat, l.Lng = 0, 0
		}
	}
	if l.City == "" {
		errs["city"] = "Alege orașul"
	} else if utf8.RuneCountInString(l.City) > 100 {
		errs["city"] = "Maxim 100 de caractere"
	} else if l.Lat == 0 && l.Lng == 0 {
		if _, has := errs["lat"]; !has {
			errs["city"] = "Oraș necunoscut – trimite și coordonatele (lat, lng)"
		}
	}

	var specs []models.ListingSpec
	if in.Specs != nil {
		specs = []models.ListingSpec{}
		for _, s := range *in.Specs {
			k, v := strings.TrimSpace(s.Key), strings.TrimSpace(s.Value)
			if k == "" && v == "" {
				continue
			}
			if k == "" || v == "" {
				errs["specs"] = "Fiecare specificație are nevoie de nume și valoare"
				continue
			}
			if utf8.RuneCountInString(k) > 80 || utf8.RuneCountInString(v) > 255 {
				errs["specs"] = "Specificație prea lungă (nume max 80, valoare max 255 caractere)"
				continue
			}
			specs = append(specs, models.ListingSpec{Key: k, Value: v, SortOrder: len(specs)})
		}
		if len(specs) > MaxSpecs {
			errs["specs"] = fmt.Sprintf("Maxim %d specificații", MaxSpecs)
		}
	}
	return specs, errs
}

// verifyCaptcha checks the token; writes 400 captcha_failed on failure.
func (h *handler) verifyCaptcha(c *gin.Context, token string) bool {
	ok, err := h.deps.Captcha.Verify(c.Request.Context(), token, c.ClientIP())
	if err != nil || !ok {
		httpx.CaptchaFailed(c)
		return false
	}
	return true
}

// NewRef returns an unused listing reference "SV-" + 7 digits.
func NewRef(db *gorm.DB) (string, error) {
	for i := 0; i < 20; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(9000000))
		if err != nil {
			return "", err
		}
		ref := fmt.Sprintf("SV-%07d", n.Int64()+1000000)
		var cnt int64
		if err := db.Unscoped().Model(&models.Listing{}).Where("ref = ?", ref).Count(&cnt).Error; err != nil {
			return "", err
		}
		if cnt == 0 {
			return ref, nil
		}
	}
	return "", errors.New("listings: could not generate a unique ref")
}

// CodeEmailNotVerified is the error code of POST /listings when
// REQUIRE_VERIFIED_EMAIL=true and the caller's e-mail is not verified (403).
const CodeEmailNotVerified = "email_not_verified"

// publish sets published_at (first time) and a fresh expires_at.
func publish(l *models.Listing, now time.Time) {
	if l.PublishedAt == nil {
		t := now
		l.PublishedAt = &t
	}
	exp := now.Add(models.ListingLifetime)
	l.ExpiresAt = &exp
}

func (h *handler) create(c *gin.Context) {
	if h.deps.Cfg.RequireVerifiedEmail {
		if u := auth.CurrentUser(c); u != nil && !u.EmailVerified {
			httpx.Error(c, http.StatusForbidden, CodeEmailNotVerified, "Confirmă adresa de e-mail înainte de a publica un anunț")
			return
		}
	}
	var in listingInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	status := models.ListingStatusActive
	if in.Status != nil && strings.TrimSpace(*in.Status) != "" {
		status = strings.TrimSpace(*in.Status)
	}
	db := h.db(c)
	l := models.Listing{UserID: auth.UserID(c), Currency: models.CurrencyRON}
	specs, errs := h.apply(db, &in, &l, true)
	if status != models.ListingStatusActive && status != models.ListingStatusDraft {
		errs["status"] = "Status invalid (draft sau active)"
	}
	if len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}
	if status != models.ListingStatusDraft && !h.verifyCaptcha(c, in.CaptchaToken) {
		return
	}
	l.Status = status
	if status == models.ListingStatusActive {
		publish(&l, time.Now().UTC())
	}
	l.Specs = specs
	err := db.Transaction(func(tx *gorm.DB) error {
		ref, err := NewRef(tx)
		if err != nil {
			return err
		}
		l.Ref = ref
		cat := l.Category
		l.Category = models.Category{}
		if err := tx.Omit("Category", "User", "Buyer").Create(&l).Error; err != nil {
			return err
		}
		l.Category = cat
		return nil
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	full, ok := h.load(c, l.ID)
	if !ok {
		return
	}
	httpx.OK(c, http.StatusCreated, serialize.ListingWithSellerStats(db, full, l.UserID, nil, nil))
}

func (h *handler) update(c *gin.Context) {
	l, ok := h.loadOwned(c, false)
	if !ok {
		return
	}
	var in listingInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	if l.Status == models.ListingStatusRemoved {
		httpx.Forbidden(c, "Anunțul a fost eliminat de un administrator")
		return
	}
	if l.Status == models.ListingStatusSold {
		httpx.Conflict(c, "Un anunț vândut nu mai poate fi modificat")
		return
	}
	db := h.db(c)
	specs, errs := h.apply(db, &in, l, false)
	newStatus := ""
	if in.Status != nil && strings.TrimSpace(*in.Status) != "" && *in.Status != l.Status {
		newStatus = strings.TrimSpace(*in.Status)
		if newStatus != models.ListingStatusActive && newStatus != models.ListingStatusDraft {
			errs["status"] = "Status invalid (draft sau active)"
		}
	}
	if len(errs) > 0 {
		httpx.ValidationError(c, errs)
		return
	}
	if newStatus != "" {
		neverPublished := l.PublishedAt == nil
		if msg := transition(l, newStatus, time.Now().UTC()); msg != "" {
			httpx.Conflict(c, msg)
			return
		}
		// First publication of a draft requires the captcha.
		if newStatus == models.ListingStatusActive && neverPublished && !h.verifyCaptcha(c, in.CaptchaToken) {
			return
		}
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Listing{}).Where("id = ?", l.ID).Select(
			"title", "description", "category_id", "price", "currency", "condition", "accepts_offers",
			"city", "area", "lat", "lng", "status", "published_at", "expires_at", "updated_at",
		).Updates(map[string]any{
			"title": l.Title, "description": l.Description, "category_id": l.CategoryID, "price": l.Price,
			"currency": l.Currency, "condition": l.Condition, "accepts_offers": l.AcceptsOffers,
			"city": l.City, "area": l.Area, "lat": l.Lat, "lng": l.Lng, "status": l.Status,
			"published_at": l.PublishedAt, "expires_at": l.ExpiresAt, "updated_at": time.Now().UTC(),
		}).Error; err != nil {
			return err
		}
		if specs != nil {
			if err := tx.Where("listing_id = ?", l.ID).Delete(&models.ListingSpec{}).Error; err != nil {
				return err
			}
			for i := range specs {
				specs[i].ListingID = l.ID
			}
			if len(specs) > 0 {
				if err := tx.Create(&specs).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	full, ok := h.load(c, l.ID)
	if !ok {
		return
	}
	fav := serialize.FavoriteSet(db, l.UserID, []uint{l.ID})
	httpx.OK(c, http.StatusOK, serialize.ListingWithSellerStats(db, full, l.UserID, fav, nil))
}

func (h *handler) delete(c *gin.Context) {
	l, ok := h.loadOwned(c, true)
	if !ok {
		return
	}
	if err := h.db(c).Delete(&models.Listing{}, l.ID).Error; err != nil {
		httpx.Internal(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"ok": true})
}
