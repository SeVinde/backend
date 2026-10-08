package admin

import (
	"reflect"
	"strings"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/models"
)

// Column types exposed by GET /admin/schema.
const (
	TypeString   = "string"
	TypeInt      = "int"
	TypeFloat    = "float"
	TypeBool     = "bool"
	TypeDatetime = "datetime"
	TypeEnum     = "enum"
	TypeText     = "text"
	TypeJSON     = "json"
)

// Relation describes a foreign key column: the referenced table, the column
// of that table used as a human label and the derived key added to every row
// of list/detail responses (e.g. user_id -> "user_name").
type Relation struct {
	Table      string `json:"table"`
	LabelField string `json:"label_field"`
	DisplayKey string `json:"display_key,omitempty"`
}

// Column describes one column of a table (derived by reflection).
type Column struct {
	Name       string    `json:"name"`
	Label      string    `json:"label"`
	Type       string    `json:"type"`
	Editable   bool      `json:"editable"`
	Required   bool      `json:"required"`
	Nullable   bool      `json:"nullable"`
	Sortable   bool      `json:"sortable"`
	Filterable bool      `json:"filterable"`
	WriteOnly  bool      `json:"write_only,omitempty"`
	Enum       []string  `json:"enum,omitempty"`
	Min        *float64  `json:"min,omitempty"`
	Max        *float64  `json:"max,omitempty"`
	Relation   *Relation `json:"relation,omitempty"`

	index      []int // struct field index; nil for virtual columns
	hasDefault bool  // gorm default:... tag
	prefixOnly bool  // secrets: only a prefix is shown (token_hash)
}

// Action is a table-specific POST /admin/<table>/:id/<name> endpoint.
type Action struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	Confirm bool   `json:"confirm"`
}

// Table is one entry of the admin registry.
type Table struct {
	Name       string
	Label      string
	New        func() any // pointer to a zero model
	NewSlice   func() any // pointer to an empty slice of models
	Searchable []string   // columns matched by ?q= (LIKE, case-insensitive)
	Preloads   []string   // relations preloaded for GET /:id
	SoftDelete bool
	LabelField string // column used as human label by relations
	Actions    []Action

	enums     map[string][]string
	types     map[string]string
	bounds    map[string][2]float64
	readOnly  map[string]bool // extra non-editable columns
	optional  map[string]bool // not required even if NOT NULL (auto-filled)
	Columns   []*Column
	byName    map[string]*Column
	modelType reflect.Type
}

// Col returns the column named name, or nil.
func (t *Table) Col(name string) *Column { return t.byName[name] }

// relationTargets maps foreign key columns to the referenced table.
var relationTargets = map[string]string{
	"user_id":         "users",
	"buyer_id":        "users",
	"seller_id":       "users",
	"sender_id":       "users",
	"reviewer_id":     "users",
	"reporter_id":     "users",
	"from_user_id":    "users",
	"to_user_id":      "users",
	"resolved_by":     "users",
	"listing_id":      "listings",
	"category_id":     "categories",
	"parent_id":       "categories",
	"conversation_id": "conversations",
	"offer_id":        "offers",
	"message_id":      "messages",
}

// labelFields is the label column of the tables referenced by relations.
var labelFields = map[string]string{
	"users":         "name",
	"listings":      "title",
	"categories":    "name",
	"conversations": "id",
	"offers":        "amount",
	"messages":      "text",
}

// displayKey returns the derived row key for a relation column
// ("user_id" -> "user_name", "listing_id" -> "listing_title",
// "resolved_by" -> "resolved_by_name"), or "" when no label is resolved.
func displayKey(col, table string) string {
	label := labelFields[table]
	if table != "users" && table != "listings" && table != "categories" {
		return ""
	}
	return strings.TrimSuffix(col, "_id") + "_" + label
}

var (
	timeType      = reflect.TypeOf(time.Time{})
	deletedAtType = reflect.TypeOf(gorm.DeletedAt{})
)

// buildColumns derives the column list of t from its model struct.
func (t *Table) buildColumns() {
	t.modelType = reflect.TypeOf(t.New()).Elem()
	t.byName = map[string]*Column{}
	for i := 0; i < t.modelType.NumField(); i++ {
		f := t.modelType.Field(i)
		if !f.IsExported() {
			continue
		}
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "-" || name == "" {
			continue // hidden (password_hash) or untagged
		}
		gormTag := f.Tag.Get("gorm")
		typ, nullable, ok := columnType(f.Type, gormTag)
		if !ok {
			continue // relation (struct / slice / pointer to struct)
		}
		c := &Column{
			Name:       name,
			Label:      columnLabel(name),
			Type:       typ,
			Nullable:   nullable,
			Sortable:   true,
			index:      f.Index,
			hasDefault: strings.Contains(gormTag, "default:"),
		}
		if over, ok := t.types[name]; ok {
			c.Type = over
		}
		if e, ok := t.enums[name]; ok {
			c.Type = TypeEnum
			c.Enum = append([]string(nil), e...)
		}
		if b, ok := t.bounds[name]; ok {
			lo, hi := b[0], b[1]
			c.Min, c.Max = &lo, &hi
		}
		switch name {
		case "id", "created_at", "updated_at", "deleted_at":
			c.Editable = false
		case "token_hash":
			c.Editable = false
			c.prefixOnly = true
		default:
			c.Editable = !t.readOnly[name]
		}
		c.Required = c.Editable && !nullable && !c.hasDefault && c.Type != TypeBool &&
			strings.Contains(gormTag, "not null") && !t.optional[name]
		c.Filterable = c.Type != TypeText && c.Type != TypeJSON && c.Type != TypeDatetime && !c.prefixOnly
		if target, ok := relationTargets[name]; ok && name != "id" {
			c.Relation = &Relation{Table: target, LabelField: labelFields[target], DisplayKey: displayKey(name, target)}
		}
		t.Columns = append(t.Columns, c)
		t.byName[name] = c
	}
	if t.Name == "users" {
		// Virtual write-only column: plain password, hashed into password_hash.
		c := &Column{Name: "password", Label: "Parolă", Type: TypeString, Editable: true, Required: true, WriteOnly: true}
		t.Columns = append(t.Columns, c)
		t.byName[c.Name] = c
	}
}

// columnType maps a Go field type to a schema type. ok=false for relations.
func columnType(rt reflect.Type, gormTag string) (typ string, nullable, ok bool) {
	if rt == deletedAtType {
		return TypeDatetime, true, true
	}
	if rt.Kind() == reflect.Pointer {
		nullable = true
		rt = rt.Elem()
	}
	if rt == timeType {
		return TypeDatetime, nullable, true
	}
	switch rt.Kind() {
	case reflect.String:
		if strings.Contains(gormTag, "type:text") {
			return TypeText, nullable, true
		}
		return TypeString, nullable, true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return TypeInt, nullable, true
	case reflect.Float32, reflect.Float64:
		return TypeFloat, nullable, true
	case reflect.Bool:
		return TypeBool, nullable, true
	}
	return "", false, false
}

func newTable[T any](name, label string, searchable ...string) *Table {
	return &Table{
		Name:       name,
		Label:      label,
		New:        func() any { return new(T) },
		NewSlice:   func() any { return &[]T{} },
		Searchable: searchable,
		enums:      map[string][]string{},
		types:      map[string]string{},
		bounds:     map[string][2]float64{},
		readOnly:   map[string]bool{},
		optional:   map[string]bool{},
	}
}

var (
	restoreAction = Action{Name: "restore", Label: "Restaurează", Confirm: false}
	tableOrder    []string
	registry      = map[string]*Table{}
)

func register(t *Table) {
	if t.SoftDelete {
		t.Actions = append(t.Actions, restoreAction)
	}
	if t.LabelField == "" {
		t.LabelField = labelFields[t.Name]
		if t.LabelField == "" {
			t.LabelField = "id"
		}
	}
	t.buildColumns()
	tableOrder = append(tableOrder, t.Name)
	registry[t.Name] = t
}

// Tables returns the registered tables in display order.
func Tables() []*Table {
	out := make([]*Table, 0, len(tableOrder))
	for _, n := range tableOrder {
		out = append(out, registry[n])
	}
	return out
}

// Lookup returns the registered table named name.
func Lookup(name string) (*Table, bool) {
	t, ok := registry[name]
	return t, ok
}

func init() {
	users := newTable[models.User]("users", "Utilizatori", "email", "name", "phone", "city")
	users.SoftDelete = true
	users.enums["role"] = models.Roles
	users.enums["status"] = models.UserStatuses
	users.Actions = []Action{
		{Name: "ban", Label: "Blochează", Confirm: true},
		{Name: "unban", Label: "Deblochează"},
		{Name: "make-admin", Label: "Fă administrator", Confirm: true},
	}
	register(users)

	listings := newTable[models.Listing]("listings", "Anunțuri", "title", "description", "ref", "city", "area")
	listings.SoftDelete = true
	listings.Preloads = []string{"Images", "Specs"}
	listings.enums["condition"] = models.Conditions
	listings.enums["status"] = models.ListingStatuses
	listings.enums["currency"] = models.Currencies
	listings.optional["ref"] = true // generated when empty
	listings.bounds["price"] = [2]float64{0, 1e12}
	listings.Actions = []Action{
		{Name: "approve", Label: "Aprobă"},
		{Name: "remove", Label: "Elimină", Confirm: true},
		{Name: "promote", Label: "Promovează / retrage promovarea"},
	}
	register(listings)

	register(newTable[models.Category]("categories", "Categorii", "name", "slug"))

	images := newTable[models.ListingImage]("listing_images", "Imagini anunțuri", "url")
	register(images)

	register(newTable[models.ListingSpec]("listing_specs", "Specificații", "key", "value"))
	register(newTable[models.Favorite]("favorites", "Favorite"))

	ss := newTable[models.SavedSearch]("saved_searches", "Căutări salvate", "query", "city")
	ss.enums["condition"] = models.Conditions
	register(ss)

	conv := newTable[models.Conversation]("conversations", "Conversații", "last_message_preview")
	conv.enums["status"] = models.ConversationStatuses
	register(conv)

	msgs := newTable[models.Message]("messages", "Mesaje", "text")
	msgs.enums["type"] = models.MessageTypes
	msgs.Preloads = []string{"Offer"}
	register(msgs)

	offers := newTable[models.Offer]("offers", "Oferte")
	offers.enums["status"] = models.OfferStatuses
	offers.enums["currency"] = models.Currencies
	offers.optional["expires_at"] = true // defaults to now + 48h
	register(offers)

	reviews := newTable[models.Review]("reviews", "Recenzii", "comment")
	reviews.bounds["rating"] = [2]float64{1, 5}
	register(reviews)

	reports := newTable[models.Report]("reports", "Rapoarte", "details")
	reports.enums["reason"] = models.ReportReasons
	reports.enums["status"] = models.ReportStatuses
	reports.Actions = []Action{
		{Name: "resolve", Label: "Rezolvă"},
		{Name: "dismiss", Label: "Respinge"},
	}
	register(reports)

	tx := newTable[models.Transaction]("transactions", "Tranzacții")
	tx.enums["currency"] = models.Currencies
	register(tx)

	notif := newTable[models.Notification]("notifications", "Notificări", "title", "body")
	notif.enums["type"] = models.NotificationTypes
	notif.types["data"] = TypeJSON
	register(notif)

	pages := newTable[models.Page]("pages", "Pagini", "slug", "title")
	pages.LabelField = "title"
	pages.types["body"] = TypeText
	register(pages)

	register(newTable[models.RefreshToken]("refresh_tokens", "Refresh tokens", "user_agent"))
	register(newTable[models.PasswordReset]("password_resets", "Resetări parolă"))
}

// columnLabels holds Romanian labels for the column names.
var columnLabels = map[string]string{
	"id": "ID", "created_at": "Creat la", "updated_at": "Actualizat la", "deleted_at": "Șters la",
	"email": "Email", "password": "Parolă", "name": "Nume", "phone": "Telefon", "avatar_url": "Avatar",
	"role": "Rol", "status": "Status", "email_verified": "Email verificat", "phone_verified": "Telefon verificat",
	"city": "Oraș", "lat": "Latitudine", "lng": "Longitudine", "bio": "Descriere", "last_login_at": "Ultima autentificare",
	"user_id": "Utilizator", "token_hash": "Token (hash)", "expires_at": "Expiră la", "revoked": "Revocat",
	"user_agent": "User agent", "used_at": "Folosit la", "parent_id": "Categorie părinte", "slug": "Slug",
	"icon": "Iconiță", "sort_order": "Ordine", "is_active": "Activă", "category_id": "Categorie",
	"title": "Titlu", "description": "Descriere", "price": "Preț", "currency": "Monedă", "condition": "Stare",
	"accepts_offers": "Acceptă oferte", "area": "Zonă", "views_count": "Vizualizări", "favorites_count": "Favorite",
	"is_promoted": "Promovat", "published_at": "Publicat la", "buyer_id": "Cumpărător", "ref": "Referință",
	"listing_id": "Anunț", "url": "URL", "width": "Lățime", "height": "Înălțime", "key": "Cheie", "value": "Valoare",
	"query": "Căutare", "price_at_save": "Preț la salvare", "min_price": "Preț minim", "max_price": "Preț maxim", "radius_km": "Rază (km)",
	"alerts_enabled": "Alerte active", "last_seen_at": "Văzut ultima dată", "seller_id": "Vânzător",
	"last_message_at": "Ultimul mesaj la", "last_message_preview": "Ultimul mesaj", "buyer_unread": "Necitite cumpărător",
	"seller_unread": "Necitite vânzător", "conversation_id": "Conversație", "sender_id": "Expeditor", "type": "Tip",
	"text": "Text", "offer_id": "Ofertă", "read_at": "Citit la", "from_user_id": "De la", "to_user_id": "Către",
	"amount": "Sumă", "message_id": "Mesaj", "reviewer_id": "Autor recenzie", "rating": "Rating", "comment": "Comentariu",
	"reporter_id": "Raportat de", "reason": "Motiv", "details": "Detalii", "resolved_by": "Rezolvat de",
	"body": "Conținut", "data": "Date (JSON)", "is_published": "Publicată",
}

func columnLabel(name string) string {
	if l, ok := columnLabels[name]; ok {
		return l
	}
	return name
}
