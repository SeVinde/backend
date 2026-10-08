# SeVinde – backend (Go)

API REST `/api/v1` pentru aplicația de anunțuri SeVinde. Go 1.24, Gin, GORM, SQLite pur Go
(fără CGO, implicit) sau Postgres. Specificația comună: [`../docs/SPEC.md`](../docs/SPEC.md).

## Pornire rapidă

```bash
cd backend
cp .env.example .env     # opțional – fără .env se folosesc valorile implicite
make seed                # admin + 6 useri demo + categorii (idempotent, poate fi rulat oricând)
make run                 # http://localhost:8080  (GET /healthz)
```

| Comandă      | Ce face |
|--------------|---------|
| `make run`   | `go run ./cmd/server` (migrează automat schema la pornire) |
| `make seed`  | `go run ./cmd/seed` – upsert după email / slug |
| `make test`  | `go test ./...` (SQLite in-memory, fără rețea) |
| `make build` | binare statice în `bin/server`, `bin/seed` |
| `make lint`  | `gofmt -l`, `go vet` (+ `golangci-lint` dacă e instalat) |

Docker (contextul de build este **rădăcina repo-ului**; imaginea conține și build-ul admin în `/app/admin`, `ADMIN_DIR=/app/admin`):
`docker build -f backend/Dockerfile -t sevinde-api . && docker run -p 8080:8080 -e SEED_ON_START=true -v sevinde-data:/app/data sevinde-api`
(seed manual: `docker run --rm -v sevinde-data:/app/data sevinde-api /app/seed`). Cu `docker compose up --build` din rădăcină
pornesc PostgreSQL + API (seed la pornire, admin la http://localhost:8080/admin/).

Conturi seed: `admin@sevinde.ro` / `Admin123!` (rol admin) și `ioana|radu|andrei|ana|mihai|elena@sevinde.ro` /
`Parola123!` (Cluj-Napoca, cu coordonate reale pe cartiere).

> Makefile-ul setează `GOTOOLCHAIN=local` ca să nu se descarce automat un toolchain mai nou.

## Variabile de mediu

| Variabilă | Implicit | Descriere |
|---|---|---|
| `APP_ENV` | `development` | `production` ⇒ `JWT_SECRET` obligatoriu, fără chei captcha implicite, Gin release mode |
| `PORT` | `8080` | |
| `DB_DRIVER` | `sqlite` | `sqlite` \| `postgres` |
| `DB_DSN` | `./data/sevinde.db` | fișier SQLite (WAL + foreign keys) sau DSN Postgres |
| `JWT_SECRET` | – | cheie HS256; în dev lipsa ei produce un avertisment și o cheie nesigură |
| `PUBLIC_BASE_URL` | `http://localhost:8080` | prefix pentru URL-urile absolute (imagini, avatare) |
| `UPLOAD_DIR` | `./data/uploads` | servit la `/uploads/...` |
| `RECAPTCHA_SITE_KEY` / `RECAPTCHA_SECRET_KEY` | cheile de test Google (doar în non-production) | |
| `CAPTCHA_ENABLED` | `true` | `false` ⇒ verificarea e sărită (și `/captcha/config` întoarce `enabled:false`) |
| `CORS_ORIGINS` | `*` | listă separată prin virgulă |
| `ADMIN_DIR` | `""` | dacă e setat (ex. `../admin/dist`), SPA-ul admin e servit la `/admin` cu fallback la `index.html` (rute client); `/admin/assets/*` inexistente → 404, cele existente cu cache `immutable` |
| `AUTH_RATE_LIMIT` | `10` | cereri `POST /auth/*` pe minut pe IP |
| `SEED_ON_START` | `false` | `true` ⇒ serverul rulează seed-ul idempotent (`internal/seed`) după migrare, la fiecare pornire |
| `SMTP_HOST` | `""` | server SMTP; gol ⇒ `mailer.LogMailer` (e-mailurile – coduri de verificare, resetări de parolă – apar doar în log) |
| `SMTP_PORT` | `587` | `465` ⇒ TLS implicit; altfel STARTTLS (obligatoriu dacă `SMTP_USER` e setat – parola nu pleacă în clar) |
| `SMTP_USER` / `SMTP_PASS` | `""` | autentificare PLAIN (opțională) |
| `SMTP_FROM` | `SeVinde <no-reply@sevinde.ro>` | expeditorul |
| `REQUIRE_VERIFIED_EMAIL` | `false` | `true` ⇒ `POST /listings` cere e-mail verificat (403 `email_not_verified`) |
| `EXPIRY_JOB_INTERVAL` | `1h` | perioada jobului de expirare a anunțurilor (durată Go: `30m`, `2h`); `0` = dezactivat |

## Structură

```
cmd/server        pornește API-ul (graceful shutdown)
cmd/seed          rulează seed-ul (internal/seed) o dată
internal/seed     seed idempotent: admin + useri demo, categorii, 33 anunțuri cu imagini PNG generate, favorite, căutări salvate,
                  recenzii, tranzacții, rapoarte, 5 conversații cu oferte + notificări (conversations.go, sărit dacă există
                  conversații), pagini de conținut (pages.go); folosit și de server când SEED_ON_START=true
internal/app      Deps (DB, Cfg, Storage, Captcha) – NU importă handler-e
internal/config   încărcare env (+ .env opțional)
internal/db       Open(cfg), OpenSQLite(dsn, gcfg), AutoMigrate(db)
internal/models   toate modelele din SPEC §2 + PasswordReset, constante enum
internal/httpx    răspunsuri, erori, paginare, BindJSON, ParseID
internal/auth     bcrypt, JWT, refresh tokens, middleware-uri
internal/ratelimit limiter în memorie (fereastră glisantă) + middleware
internal/serialize obiectele JSON din SPEC §3 (User, Listing, Conversation, Message, Offer…)
internal/storage  Storage + LocalStorage (jpg/png/webp, max 8 MB, nume uuid)
internal/images   upload/ștergere/reordonare imagini anunț (comun pentru /listings/:id/images și /admin/listings/:id/images)
internal/captcha  Verifier (Google siteverify) + Static (fake pentru teste)
internal/geo      Haversine, BoundingBox, Cities (~44 orașe), FindCity
internal/search   căutarea de anunțuri comună (GET /listings + saved searches): Filters, Apply, Find, Count, Label, ExpireDue
internal/mailer    Mailer{Send(to, subject, text)}: SMTP (net/smtp, TLS/STARTTLS), LogMailer, Recorder (teste)
internal/jobs     RunExpiry / Start: expirarea anunțurilor + avertizare cu 3 zile înainte (ticker în cmd/server)
internal/blocks   Exists(db,a,b) / Has / BlockedBy – blocări între utilizatori (models.UserBlock)
internal/chatcore tranzițiile chat/oferte fără Gin (AppendMessage, SendText, PlaceOffer, ClaimOffer, ApplyAccepted,
                  MarkRead) – folosite de handlers/chat și de seed
internal/handlers auth, categories, cities, captcha (+ modulele celorlalți agenți)
internal/server   New(deps) *gin.Engine – CORS, /healthz, /uploads, /admin, /api/v1
internal/testutil DB in-memory, server de test, helper-e HTTP
```

---

## Pentru autorii de module

### 1. Înregistrarea unui modul

Fiecare modul e un pachet `internal/handlers/<modul>` care expune:

```go
package listings

import (
	"github.com/gin-gonic/gin"

	"sevinde/internal/app"
	"sevinde/internal/auth"
)

func Register(api *gin.RouterGroup, deps app.Deps) {
	h := &handler{deps: deps}
	api.GET("/listings", auth.OptionalAuth(deps.DB), h.search)
	api.POST("/listings", auth.RequireAuth(deps.DB), h.create)
	// admin: g := api.Group("/admin", auth.RequireAuth(deps.DB), auth.RequireAdmin())
}
```

Apoi adaugă o linie în `internal/server/router.go` (blocul marcat „Module înregistrate de alți agenți”):
`listings.Register(api, deps)`. `server.Deps` este alias pentru `app.Deps`.

```go
type Deps struct {
	DB      *gorm.DB          // folosește deps.DB.WithContext(c.Request.Context())
	Cfg     *config.Config    // PublicBaseURL, UploadDir, CaptchaEnabled, ...
	Storage storage.Storage
	Captcha captcha.Verifier
	Mailer  mailer.Mailer     // poate fi nil: folosește deps.Mail() (fallback LogMailer)
}
```

În teste: `testutil.NewTestServerWith(t, func(d *app.Deps) { d.Mailer = rec })` cu `rec := &mailer.Recorder{}`
(`rec.Last("ioana@example.com")` întoarce ultimul e-mail).

### 2. `httpx` – răspunsuri și erori

```go
httpx.OK(c, http.StatusOK, data)                         // c.JSON
httpx.Error(c, 409, httpx.CodeConflict, "mesaj")          // {"error":{"code","message"}} + Abort
httpx.ValidationError(c, map[string]string{"title": "Titlul trebuie să aibă minim 16 caractere"}) // 422
httpx.NotFound(c, "")  httpx.Forbidden(c, "")  httpx.Unauthorized(c, "")
httpx.Conflict(c, msg) httpx.BadRequest(c, msg) httpx.CaptchaFailed(c) httpx.Internal(c, err) // 500 + log

var req struct {
	Title string `json:"title" binding:"required,min=16,max=80"`
}
if !httpx.BindJSON(c, &req) { return }                    // 422 validation_error cu fields (nume JSON)

id, ok := httpx.ParseID(c, "id"); if !ok { return }        // 404 dacă nu e uint > 0

page, perPage := httpx.Paginate(c)                         // ?page=1&per_page=20 (max 100)
q.Offset(httpx.Offset(page, perPage)).Limit(perPage).Find(&rows)
httpx.OK(c, 200, httpx.Paged(items, total, page, perPage)) // {"items":[],"total","page","per_page"}
```

Coduri: `CodeValidation`(422) `CodeUnauthorized`(401) `CodeForbidden`(403) `CodeNotFound`(404)
`CodeConflict`(409) `CodeCaptchaFailed`(400) `CodeRateLimited`(429) `CodeInternal`(500).

### 3. `auth` – autentificare

```go
auth.RequireAuth(db)   // 401 fără token valid; 403 pentru conturi banned; userul e încărcat din DB
auth.OptionalAuth(db)  // setează userul dacă există token valid, altfel anonim
auth.RequireAdmin()    // după RequireAuth; 403 dacă role != admin

auth.UserID(c)      // uint, 0 = anonim
auth.CurrentUser(c) // *models.User sau nil
auth.IsAdmin(c)     // bool

auth.HashPassword(p) / auth.CheckPassword(hash, p)
auth.IssueTokens(db, &user, userAgent) (auth.TokenPair, error)
auth.RevokeAllRefreshTokens(db, userID)   // ex. la ban
```

Rate limit: `ratelimit.Middleware(ratelimit.New(20, time.Hour), ratelimit.ByUser)` (după `RequireAuth`) –
răspunde 429 `rate_limited`. Cheie: `ratelimit.ByIP` / `ratelimit.ByUser` sau propria funcție. Creează
limiter-ul o singură dată, în `Register`.

### 4. `serialize` – obiectele JSON (SPEC §3)

URL-urile se stochează relativ (`/uploads/...`) și se fac absolute cu `serialize.AbsURL(path)`
(baza = `PUBLIC_BASE_URL`, configurată în `server.New`). `serialize.ImageURL(cfg, path)` face același lucru explicit.

```go
serialize.PriceLabel(1200, "RON")   // "1 200 lei"; EUR -> "1 200 €"
serialize.Time(t) / serialize.TimePtr(&t) // ISO-8601 UTC

st := serialize.LoadUserStats(db, userID)   // active_listings, sold, rating, reviews_count, response_time_label
serialize.User(&u, &st)                      // User public (stats nil ⇒ stats zero, label "–")
serialize.UserPrivate(&u)                    // /auth/me (setează h["stats"] = st.ToMap() dacă vrei stats)

// Listing: preload Images, Specs, Category, User
fav := serialize.FavoriteSet(db, viewerID, ids)                 // map[listingID]bool
serialize.Listing(&l, viewerID, fav, distPtr)                   // complet; is_favorite doar dacă viewerID != 0
serialize.ListingSummary(&l, viewerID, fav, distPtr)            // pentru liste (descriere trunchiată la 160)
serialize.ListingWithSellerStats(db, &l, viewerID, fav, distPtr) // pagina anunțului (seller cu stats)
serialize.ListingShort(&l)                                      // {id,title,price,price_label,currency,image_url,status}

// Chat: preload Listing.Images, Buyer, Seller (și Message.Offer pentru mesajele de tip offer)
serialize.Conversation(&conv, viewerID, lastMsg, lastOffer, statsByUserID) // role, other_user, unread_count…
serialize.Message(&m, viewerID)   // is_mine, offer (dacă e preîncărcat)
serialize.Offer(&o)               // amount_label
```

`Listing` mai conține câmpurile auxiliare `cover_url`, `category_id`, `user_id`, `buyer_id`.
`GET /listings/:id` adaugă `seller.phone` doar pentru un apelant autentificat (`User` public nu are telefon);
anonimii văd butonul „Telefon” ca invitație la login.

### 5. `storage`

```go
path, err := deps.Storage.Save(ctx, "listings/42", fh.Filename, file) // "/uploads/listings/42/<uuid>.jpg"
// err: storage.ErrUnsupportedType (doar jpg/png/webp, detectat după conținut), storage.ErrTooLarge (> 8 MB)
deps.Storage.Delete(path)        // ignoră fișierele lipsă și URL-urile externe
storage.IsLocal(url)             // true pentru "/uploads/..."
```

Salvează în DB exact `path` întors de `Save`.

### 6. Captcha

```go
ok, err := deps.Captcha.Verify(c.Request.Context(), req.CaptchaToken, c.ClientIP())
if err != nil || !ok { httpx.CaptchaFailed(c); return }       // 400 captcha_failed
```

`Verify` întoarce `true` când `CAPTCHA_ENABLED=false` sau secretul e gol. `captchah.Enabled(deps)`
(pachetul `internal/handlers/captcha`) spune dacă verificarea e activă.

### 7. `geo`

```go
minLat, maxLat, minLng, maxLng := geo.BoundingBox(lat, lng, radiusKm)
q = q.Where("lat BETWEEN ? AND ? AND lng BETWEEN ? AND ?", minLat, maxLat, minLng, maxLng)
d := geo.Haversine(lat, lng, l.Lat, l.Lng)   // km, filtrează exact în Go
city, ok := geo.FindCity("cluj-napoca")      // fără diacritice / case-insensitive
```

`categories.DescendantIDs(db, id)` (pachetul `internal/handlers/categories`) întoarce id-ul + toate subcategoriile.

### 8. Modele

Toate în `internal/models` (`models.All()` = ordinea de migrare). Constante enum: `models.ListingStatusActive`,
`models.ConditionUsed`, `models.OfferStatusPending`, … și liste (`models.ListingStatuses`, …) + `models.In(v, list)`.
Câmpurile nullable sunt pointeri. `Listing.Lat/Lng` sunt `float64` (folosește coordonatele orașului ca
fallback). `Offer.MessageID` nu are FK (evită ciclul messages↔offers). Timpii sunt stocați în UTC.

### 9. Teste – `testutil`

Testele de handler stau în pachete externe (`package listings_test`) ca să nu apară cicluri de import.

```go
func TestCreateListing(t *testing.T) {
	r, deps := testutil.NewTestServer(t)            // DB in-memory, captcha fake (true), storage în t.TempDir()
	token, user := testutil.RegisterAndLogin(t, r, "ioana@example.com")
	w := testutil.DoJSON(t, r, "POST", "/api/v1/listings", map[string]any{"title": "..."}, token)
	if w.Code != http.StatusCreated { t.Fatal(w.Body.String()) }
	body := testutil.Decode(t, w)
	_ = deps.DB; _ = user; _ = body
}

// variante:
r, deps := testutil.NewTestServerWith(t, func(d *app.Deps) { d.Captcha = captcha.Static{Result: false} })
db := testutil.NewTestDB(t)
testutil.MakeAdmin(t, deps.DB, user.ID)
```

Notă SQLite in-memory: pool-ul are o singură conexiune – în interiorul `db.Transaction(func(tx *gorm.DB) error {...})`
folosește **doar `tx`** (folosirea `db` din exterior blochează testul).

---

## Flux chat/oferte

Module: `internal/handlers/chat` (conversații, mesaje, oferte), `internal/handlers/notifications`
și helper-ul fără Gin `internal/notify` (`notify.Create(db, userID, typ, title, body, data)` – merge și cu `tx`).

**Conversații** (`open` → `reserved` → `sold`/`closed`). `POST /conversations {listing_id}` găsește sau creează
conversația apelantului (= cumpărător): 201 la creare, 200 dacă exista deja (chiar dacă anunțul nu mai e activ).
Proprietarul nu poate deschide cu sine (422), anunț inexistent → 404, anunț non-`active` la creare → 409.
Vânzătorul vede o conversație abia după primul mesaj/ofertă (cele goale rămân doar la cumpărător).
`GET /conversations` întoarce lista paginată + `counts:{buy, sell, buy_unread, sell_unread}` (tab-urile din app);
în listă `other_user.stats` sunt zero, în `GET /conversations/:id` sunt calculate.
Toate rutele `/conversations/:id*` sunt doar pentru participanți (altfel 403).

**Mesaje.** `text` 1–2000 caractere (trim). Fiecare mesaj (inclusiv ofertă/sistem) actualizează
`last_message_at/preview` și incrementează `buyer_unread`/`seller_unread` al *celuilalt*; mesajele text și
ofertele creează notificări (`message` / `offer`). `POST /:id/read` pune pe 0 unread-ul apelantului și
setează `read_at` pe mesajele primite. `GET /:id/messages`: crescător după id; `after_id` = mesajele mai noi
(polling), altfel ultimele `limit` (implicit 50, max 100), opțional înainte de `before_id`; `has_more`.

**Oferte** (`pending` → `accepted` | `declined` | `countered` | `expired`, expiră după 48 h).

| Acțiune | Cine | Efect |
|---|---|---|
| `POST /conversations/:id/offers {amount>0}` | orice participant | ofertă `pending` către celălalt + mesaj `offer` + notificare; ofertele `pending` anterioare ale aceluiași user din conversație → `countered`. Anunțul trebuie `active`/`reserved` și cu `accepts_offers` (altfel 422) |
| `POST /offers/:id/accept` | doar destinatarul, oferta `pending` și neexpirată | `accepted`; restul ofertelor `pending` din conversație → `declined`; conversația → `reserved`; anunțul → `reserved` cu `buyer_id` = cumpărătorul conversației; mesaj sistem „Ofertă acceptată · 1 900 lei”; notificare autorului. 409 dacă anunțul nu mai e disponibil / e rezervat altcuiva |
| `POST /offers/:id/decline` | destinatarul | `declined` + mesaj sistem „Ofertă refuzată” + notificare |
| `POST /offers/:id/counter {amount}` | destinatarul | oferta veche → `countered`, ofertă nouă `pending` de la destinatar (mesaj „Contraofertă: …”) |

Non-destinatar → 403; ofertă care nu mai e `pending` → 409. Expirarea e *lazy*: la citirea conversației,
mesajelor, listei de conversații și la acțiunile pe ofertă, ofertele `pending` cu `expires_at < now` devin `expired`.
Răspunsurile ofertelor = `Offer` + `message` (mesajul creat) + `conversation_status`.
Trecerea în `sold` (și conversația → `sold`) o face modulul listings (`PATCH /listings/:id/status`).

**Notificări.** `GET /notifications?page&per_page&unread=1` (cele mai noi primele) → listă paginată +
`unread_count`; fiecare are `data` decodat ca obiect (ex. `{conversation_id, listing_id, offer_id}`).
`POST /notifications/:id/read` (al altuia → 404), `POST /notifications/read-all` → `{updated, unread_count:0}`.

**Blocări.** `POST /users/:id/block` (pe sine → 422 `fields.id`, user inexistent → 404, idempotent) →
`{user_id, blocked:true}`; `DELETE /users/:id/block` → `{user_id, blocked:false}` (idempotent);
`GET /users/me/blocks` → `{items:[User public]}` (cele mai recente primele). Un blocaj în **oricare** sens face ca
`POST /conversations`, `POST /conversations/:id/messages`, `POST /conversations/:id/offers` și
`POST /offers/:id/counter` să răspundă 403 `{"error":{"code":"blocked","message":"Nu poți contacta acest utilizator"}}`.
`GET /conversations` (listă + `counts`) ascunde conversațiile cu utilizatorii blocați *de apelant*; cel blocat le vede în
continuare. `GET /conversations/:id` (și `POST /conversations`) au `is_blocked` (apelantul l-a blocat pe celălalt) și
`blocked_by_other`. Citirea conversației/mesajelor și accept/decline rămân permise.

**Seed demo** (`internal/seed/conversations.go`): ioana→radu (iPhone, ofertă pending de la ioana), andrei→ioana
(bicicletă, ofertă 700 → contraofertă pending 800 de la ioana), mihai→ioana (masă, ofertă 900 acceptată ⇒ conversație și
anunț `reserved`, `buyer_id`=mihai), ana↔radu (Canon, doar mesaje), elena→ioana (espressor vândut, conversație `sold`).
Mesajele trec prin `chatcore`, deci `last_message_*`, unread-urile și notificările sunt ca în aplicație; ioana mai are
2 notificări `saved_search`; notificările ei mai vechi de 20 h sunt citite.

---

## E-mail, verificare cont și joburi

**Verificare e-mail.** La `POST /auth/register` se generează un cod de 6 cifre (valabil 15 min, stocat ca sha256 în
`email_verifications`, un rând/user) și se trimite prin `deps.Mail()`; răspunsul e neschimbat (`user.email_verified=false`).
O eroare de trimitere doar se loghează.

| Rută | Auth | Răspuns |
|---|---|---|
| `POST /auth/verify-email {code}` | ✓ | 200 `{email_verified:true, user: UserPrivate}`; cod greșit/expirat/după 5 încercări → 422 `fields.code` = „Cod invalid sau expirat” (fiecare încercare consumă una din cele 5, atomic). Deja verificat → 200 |
| `POST /auth/resend-verification` | ✓ | 200 `{ok:true, email_verified:false, expires_in:900}` – cod nou, încercările se resetează; mai des de 1/min/user → 429 `rate_limited` + `Retry-After`; deja verificat → 200 `{ok:true, email_verified:true}` fără e-mail |

Ambele sunt și sub limita `AUTH_RATE_LIMIT`/IP. `POST /auth/forgot-password` trimite tokenul de resetare prin e-mail
(nu îl mai loghează explicit; cu `LogMailer` apare în log ca înainte). Cu `REQUIRE_VERIFIED_EMAIL=true`, `POST /listings`
→ 403 `{"error":{"code":"email_not_verified",…}}` pentru conturile neverificate. Userii seed sunt verificați.

**Expirarea anunțurilor** (`internal/jobs`). `cmd/server` rulează `jobs.RunExpiry` la pornire și apoi la fiecare
`EXPIRY_JOB_INTERVAL` (goroutine oprită la shutdown). `RunExpiryAt(db, now) (expired, warned, err)`:
- anunțurile `active` cu `expires_at < now` → `expired` + notificare `listing` „Anunțul «…» a expirat” / „Îl poți reactiva
  din Anunțurile mele.” (`data: {listing_id, event:"expired"}`);
- anunțurile `active` care expiră în următoarele 3 zile și nu au fost avertizate pentru `expires_at` curent → notificare
  „Anunțul «…» expiră în N zile” (`1 zi` la singular; `data: {listing_id, event:"expiring", days}`) + `expiry_notified_at=now`.
  O reactivare (nou `expires_at`) duce la o nouă avertizare.

Expirarea „leneșă” din cereri (`search.ExpireDue`) folosește aceeași funcție (`jobs.ExpireDue`), deci notificarea se
trimite o singură dată, indiferent cine expiră anunțul (update condiționat pe `status = active`).

---

## Admin API

Pachetul `internal/handlers/admin`, grupul `/api/v1/admin` (`RequireAuth` + `RequireAdmin`; non-admin → 403,
anonim → 401). Registrul de tabele (`registry.go`) derivă coloanele prin reflecție din modelele GORM.

**Schema** – `GET /admin/schema`:

```json
{"order": ["users", "listings", "..."],
 "tables": {"users": {"name": "users", "label": "Utilizatori", "primary_key": "id", "label_field": "name",
   "soft_delete": true, "searchable": ["email","name","phone","city"], "filterable": ["id","email","role", "..."],
   "extra_fields": ["listings_count"],
   "actions": [{"name": "ban", "label": "Blochează", "confirm": true}, {"name": "restore", "label": "Restaurează", "confirm": false}],
   "columns": [{"name": "role", "label": "Rol", "type": "enum", "enum": ["user","admin"], "editable": true, "required": false,
                "nullable": false, "sortable": true, "filterable": true},
               {"name": "listing_id", "type": "int", "relation": {"table": "listings", "label_field": "title", "display_key": "listing_title"}, "...": "..."},
               {"name": "password", "type": "string", "write_only": true, "editable": true, "required": true}]}}}
```

Tipuri: `string|int|float|bool|datetime|enum|text|json`; opțional `min`/`max` (ex. `reviews.rating` 1–5).
`password_hash` nu apare niciodată; `token_hash` (refresh_tokens, password_resets) e read-only și afișat ca prefix
de 8 caractere + „…”. `users.password` e virtual (scriere în clar → bcrypt). `required` = obligatoriu la creare.
O acțiune se apelează `POST /admin/<table>/:id/<action.name>`.

**CRUD generic** pentru `users, listings, categories, listing_images, listing_specs, favorites, saved_searches,
conversations, messages, offers, reviews, reports, transactions, notifications, pages, refresh_tokens, password_resets`:

| Rută | Descriere |
|---|---|
| `GET /admin/<t>` | `page, per_page (max 100), q` (LIKE case-insensitive pe `searchable` + `id` exact), `sort` (orice coloană, implicit `id`), `order=asc\|desc` (implicit desc), filtre de egalitate `?status=active&user_id=3` (`null` → IS NULL; excepție: la `listings`, `category_id=X` include toate subcategoriile lui X – `categories.DescendantIDs`), `created_from/created_to` (dată sau ISO; data simplă = ziua inclusiv), `include_deleted=1` / `only_deleted=1` (doar tabele soft) → `{items,total,page,per_page}`. Filtru invalid / coloană de sortare necunoscută → 422 |
| `GET /admin/<t>/:id` | rândul (inclusiv soft-șters) + relații preîncărcate (`listings`: `images`, `specs`; `messages`: `offer`) |
| `POST /admin/<t>` | JSON → model; cheile necunoscute/read-only sunt ignorate; 422 cu `fields`, 409 pe unique/FK. `listings.ref` se generează dacă lipsește; listing creat `active` primește `published_at`/`expires_at` |
| `PATCH /admin/<t>/:id` | actualizare parțială doar pe coloanele editabile (`null` permis pe cele nullable) |
| `DELETE /admin/<t>/:id` | soft (users, listings) sau definitiv (`?hard=1` / tabele fără soft delete) → `{deleted, hard, id}`; FK RESTRICT → 409 |
| `POST /admin/<t>/:id/restore` | doar users/listings: anulează soft delete |

Rândurile sunt modelele brute (fără relații) + câmpuri derivate: pentru fiecare FK spre users/listings/categories
`<fk fără _id>_name|_title` (ex. `user_name`, `listing_title`, `category_name`, `buyer_name`, `seller_name`,
`sender_name`, `resolved_by_name`, `parent_name`), `cover_url` la listings, `listings_count` la users.

**Pagini de conținut** (`pages`, eticheta „Pagini”): `slug` (unic, normalizat la litere mici, doar `[a-z0-9-]` →
altfel 422), `title`, `body` (Markdown, tip `text`), `is_published`, `sort_order`; căutare pe slug/title. Seed-ul
(`internal/seed/pages.go`) creează `terms`, `privacy`, `help`, `about` doar dacă lipsesc (editările din admin rămân).
Public: `GET /api/v1/pages` → `{items:[{slug,title,sort_order}]}` (doar publicate) și `GET /api/v1/pages/:slug` →
`{slug,title,body,updated_at}` (nepublicată/inexistentă → 404) – pachetul `internal/handlers/pages`.

**Fotografiile anunțurilor** (aceleași reguli ca rutele publice `/listings/:id/images*`, cod comun în
`internal/images`; funcționează și pe anunțuri soft-șterse; anunț inexistent → 404):

| Rută | Descriere |
|---|---|
| `POST /admin/listings/:id/images` | multipart `files[]` (sau `files`/`file`), jpg/png/webp detectat după conținut, max 8 MB/fișier, max 10 imagini/anunț; adăugate după cele existente, cu `width/height` detectate; totul sau nimic → 201 `{images:[{id,url,sort_order,width,height}]}` (URL absolut). 422 `fields.files` la tip/mărime/limită |
| `DELETE /admin/listings/:id/images/:imageId` | șterge rândul și fișierul din storage → `{images:[...]}`; imagine a altui anunț → 404 |
| `PUT /admin/listings/:id/images/order` | `{image_ids:[...]}` – toate imaginile anunțului, fiecare o dată (altfel 422 `fields.image_ids`); prima = copertă (`cover_url`) → `{images:[...]}` |

**Acțiuni**: `POST /admin/users/:id/ban|unban|make-admin` (ban revocă refresh token-urile; auto-ban → 422),
`/admin/listings/:id/approve` (→ active, `published_at=now`, `expires_at=+60z`; deja active/sold → 409),
`/remove` (→ removed), `/promote` (toggle `is_promoted`), `/admin/reports/:id/resolve|dismiss` (`resolved_by` = adminul).
Toate întorc rândul actualizat. Adminul nu își poate șterge contul, retrage rolul sau seta `status=banned` pe sine (422).

**Statistici**: `GET /admin/stats/overview` (câmpurile din SPEC + `listings_pending`; `top_categories`:
`[{category_id, category, slug, count}]` – top 8 categorii rădăcină după anunțurile active; `latest_listings`/`latest_users`:
8 rânduri în formatul managerului). `GET /admin/stats/timeseries?metric=users|listings|messages|offers|transactions|views&days=30`
(1–365) → `{metric, days, total, points:[{date:"2026-10-01", value}]}`, câte un punct pe zi (UTC, inclusiv azi, 0 pentru
zilele fără date); gruparea se face în Go. `views` = suma `views_count` a anunțurilor create în ziua respectivă
(nu există istoric de vizualizări).
