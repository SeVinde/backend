# SeVinde – specificație tehnică comună

Aplicație de anunțuri (tip OLX) pentru România. Anunțurile se publică gratuit, dar publicarea
cere verificare Google reCAPTCHA. Trei componente, un singur repo:

| Director   | Tehnologie                                   | Rol                                   |
|------------|----------------------------------------------|---------------------------------------|
| `backend/` | Go 1.24, Gin, GORM (SQLite implicit / Postgres) | API REST `/api/v1`, uploads, admin API |
| `mobile/`  | Flutter 3.47 (Dart 3), Riverpod, go_router    | Aplicația pentru utilizatori (design „Runda 3: verde, modernizat”) |
| `admin/`   | React 18 + TypeScript + Vite + Mantine 7      | Panou admin: dashboard + manager pe fiecare tabelă |
| `design/`  | HTML de referință (`TarabaModern.dc.html`)    | Sursa de adevăr pentru UI mobil       |

Brand: **SeVinde** (logo = pătrat rotunjit verde cu litera „s”, text „sevinde”). Limba UI: română.
Moneda implicită: `RON`, afișată ca „lei” (format `1 200 lei`, separator de mii = spațiu).

---

## 1. Design tokens (din `design/TarabaModern.dc.html`, paleta `modern`)

Font: **Geist** (400/500/600/700) + **Geist Mono** pentru ID-uri/etichete tehnice. Fallback: Inter / system-ui.

| Token    | Light      | Dark       | Utilizare |
|----------|------------|------------|-----------|
| bg       | `#F3F5F2`  | `#0B0F0D`  | fundal ecran |
| surf     | `#FFFFFF`  | `#141A17`  | carduri / bare |
| surf2    | `#F1F4F0`  | `#1B2320`  | inputuri, chips inactive |
| ink      | `#0F1A14`  | `#E8EFEA`  | text principal |
| mute     | `#5B6760`  | `#93A39A`  | text secundar |
| line     | `#E3E8E3`  | `#25302B`  | borduri 1px |
| map      | `#E8EEE8`  | `#111714`  | fundal hartă placeholder |
| acc      | `#0B7A55`  | `#3DD69A`  | accent (butoane, link-uri, activ) |
| accInk   | `#FFFFFF`  | `#04140D`  | text pe accent |
| soft     | `#E1F3EA`  | `#123024`  | fundal accent moale (chips active, badge) |
| ok       | `#0B7A55`  | `#3DD69A`  | succes |
| okSoft   | `#E1F3EA`  | `#123024`  | fundal succes |
| danger   | `#C62F2F`  | `#F06A6A`  | eroare / deconectare |
| navBg    | `rgba(255,255,255,.86)` | `rgba(20,26,23,.86)` | bară navigare translucidă (blur 16) |
| tints    | `#DCE5DE #D3DDD6 #E1E6DF #D6E0DA` | `#1F2A25 #1C2622 #232D28 #1E2924` | placeholder foto |

Forme: colțuri 12–18 px pe carduri (18 pe secțiuni, 14 pe carduri de anunț, 12 pe inputuri),
butoane primare „pastilă” (înălțime 50, radius 25), căutare pastilă (50/25), chips 30/15, bară de
navigare 84 px cu 5 taburi (Acasă, Salvate, Publică (buton verde +), Mesaje, Cont).
Umbră secțiuni: `0 1px 2px rgba(16,24,20,.05)`. Titluri mari 28 px / 700 / letter-spacing -0.8.
Preț: 17 px bold pe carduri, 30 px bold pe pagina anunțului, `tabular-nums`.

Admin-ul (Mantine) folosește aceeași paletă: `primaryColor` verde `#0B7A55`, suport light/dark.

---

## 2. Model de date (GORM; `id` = uint autoincrement; timpi ISO-8601 UTC în JSON)

Toate tabelele au `created_at`, `updated_at`; cele marcate (soft) au `deleted_at` (GORM soft delete).

- **users**: email (unique, lowercase), password_hash, name, phone, avatar_url, role (`user`|`admin`),
  status (`active`|`banned`), email_verified bool, phone_verified bool, city, lat, lng, bio,
  last_login_at. (soft)
- **refresh_tokens**: user_id, token_hash (sha256), expires_at, revoked bool, user_agent.
- **categories**: parent_id (nullable), name, slug (unique), icon (string – path SVG din design pentru
  categoriile rădăcină), sort_order, is_active. Rădăcini: Auto, Imobiliare, Electronice, Casă & grădină,
  Modă, Sport & hobby, Locuri de muncă, Servicii (+ subcategorii seed, ex. Electronice › Telefoane).
- **listings** (soft): user_id, category_id, title (16–80 car.), description (≥ 20 car.), price (float64, ≥ 0),
  currency (`RON`), condition (`new`|`like_new`|`used`), accepts_offers bool,
  status (`draft`|`pending`|`active`|`reserved`|`sold`|`expired`|`removed`), city, area, lat, lng,
  views_count, favorites_count, is_promoted bool, published_at, expires_at (published+60 zile),
  buyer_id (nullable, setat la `sold`), ref (string unic afișat, ex. `SV-4821093`), expiry_notified_at (nullable –
  când s-a trimis avertizarea „expiră în N zile” pentru `expires_at` curent).
- **listing_images**: listing_id, url, sort_order, width, height. (max 10 / anunț; prima = copertă)
- **listing_specs**: listing_id, key, value, sort_order. (ex. „Marcă” → „Pegas”)
- **pages**: slug (unique, `[a-z0-9-]`), title, body (Markdown, text), is_published bool (implicit true), sort_order.
  Pagini de conținut: `terms`, `privacy`, `help`, `about` (seed idempotent – creează doar slug-urile lipsă, nu suprascrie editările din admin).
- **favorites**: user_id, listing_id (unique pereche).
- **saved_searches**: user_id, query, category_id (nullable), min_price, max_price (nullable),
  condition (nullable), accepts_offers (nullable bool), city, lat, lng, radius_km (nullable),
  alerts_enabled bool, last_seen_at. `new_count` = anunțuri active ce se potrivesc cu `published_at > last_seen_at`.
- **conversations**: listing_id, buyer_id, seller_id, last_message_at, last_message_preview,
  status (`open`|`reserved`|`sold`|`closed`), buyer_unread, seller_unread. unique(listing_id, buyer_id).
- **messages**: conversation_id, sender_id (nullable = sistem), type (`text`|`offer`|`system`), text,
  offer_id (nullable), read_at.
- **offers**: conversation_id, listing_id, from_user_id, to_user_id, amount, currency,
  status (`pending`|`accepted`|`declined`|`countered`|`expired`), expires_at (+48h), message_id.
- **reviews**: listing_id (nullable), reviewer_id, seller_id, rating 1–5, comment. unique(reviewer_id, listing_id).
- **reports**: listing_id, reporter_id, reason (`scam`|`prohibited`|`duplicate`|`wrong_category`|`other`),
  details, status (`open`|`resolved`|`dismissed`), resolved_by (nullable).
- **transactions**: listing_id, seller_id, buyer_id, amount, currency. (creată când un anunț trece în `sold`)
- **user_blocks**: blocker_id, blocked_id (unique pereche). Blocajul în oricare sens interzice contactul.
- **email_verifications**: user_id (unique), code_hash (sha256 al codului de 6 cifre), expires_at (+15 min), attempts (max 5), sent_at.
- **notifications**: user_id, type (`offer`|`message`|`saved_search`|`system`|`listing`), title, body,
  data (JSON string), read_at.

Căutarea geografică: filtrare bounding-box în SQL + distanță Haversine calculată în Go (funcționează identic
pe SQLite și Postgres). `distance_km` apare în răspuns când clientul trimite `lat,lng`.

---

## 3. API REST – convenții

- Base URL: `http://localhost:8080/api/v1`. JSON UTF-8. Header `Authorization: Bearer <access_token>`.
- Access token JWT (HS256, 15 min, claims `sub`=user id, `role`), refresh token opac (30 zile, rotit la refresh).
- Erori: `{"error": {"code": "validation_error", "message": "Titlul trebuie să aibă minim 16 caractere", "fields": {"title": "..."}}}`
  Coduri: `validation_error` 422, `unauthorized` 401, `forbidden` 403, `not_found` 404, `conflict` 409,
  `captcha_failed` 400, `rate_limited` 429, `internal` 500; specifice: `blocked` 403 (utilizatori blocați), `email_not_verified` 403.
- Liste paginate: `{"items": [...], "total": 123, "page": 1, "per_page": 20}`; `per_page` max 100.
- Obiecte returnate (câmpuri snake_case):
  - `User` public: `id, name, avatar_url, city, created_at, email_verified, phone_verified, stats:{active_listings, sold, rating, reviews_count, response_time_label}`;
    `UserPrivate` (= /auth/me) adaugă `email, phone, role, status, bio, lat, lng, last_login_at`.
  - `Listing`: `id, ref, title, description, price, currency, price_label ("850 lei"), condition, accepts_offers, status,
    category:{id,name,slug,parent_id}, city, area, lat, lng, distance_km?, views_count, favorites_count, is_promoted,
    is_favorite (dacă e autentificat), images:[{id,url,sort_order}], specs:[{key,value}], seller: User,
    published_at, expires_at, created_at, updated_at`. În liste `description` se trunchiază la 160 car.
    În `GET /listings/:id`, pentru un apelant autentificat, `seller` include și `phone` (numărul afișat de butonul „Telefon”).
  - `Conversation`: `id, listing: Listing(scurt: id,title,price,price_label,currency,image_url,status), buyer: User, seller: User,
    other_user: User (din perspectiva apelantului), role ("buy"|"sell"), status, unread_count, last_message: Message?, last_offer: Offer?, last_message_at`.
  - `Message`: `id, conversation_id, sender_id, type, text, offer: Offer?, created_at, read_at, is_mine`.
  - `Offer`: `id, conversation_id, listing_id, from_user_id, to_user_id, amount, currency, amount_label, status, expires_at, created_at`.

### 3.1 Public / utilizator

| Metodă | Rută | Auth | Descriere |
|---|---|---|---|
| GET | `/healthz` | – | `{status:"ok", db:"ok", version}` |
| GET | `/captcha/config` | – | `{enabled: bool, site_key}` |
| GET | `/captcha` | – | Pagină HTML cu widget reCAPTCHA v2; la succes apelează `window.Captcha.postMessage(token)` (canal JS pentru WebView) și afișează tokenul în `#token` |
| POST | `/auth/register` | – | `{email, password(≥8), name, phone?}` → `{user, access_token, refresh_token}` |
| POST | `/auth/login` | – | `{email, password}` → idem. Cont `banned` → 403 |
| POST | `/auth/refresh` | – | `{refresh_token}` → tokenuri noi |
| POST | `/auth/logout` | ✓ | `{refresh_token}` revocă |
| GET | `/auth/me` | ✓ | UserPrivate |
| PATCH | `/auth/me` | ✓ | `{name?, phone?, city?, lat?, lng?, bio?}` |
| POST | `/auth/me/avatar` | ✓ | multipart `file` → `{avatar_url}` |
| POST | `/auth/change-password` | ✓ | `{current_password, new_password}` → `{ok, access_token, refresh_token, expires_in}`; toate refresh token-urile vechi sunt revocate, clientul păstrează perechea nouă |
| POST | `/auth/forgot-password` | – | `{email}` → 200 mereu; tokenul se trimite prin e-mail (`SMTP_*`; fără `SMTP_HOST` apare în log) |
| POST | `/auth/reset-password` | – | `{token, new_password}` |
| POST | `/auth/verify-email` | ✓ | `{code}` (6 cifre, trimis prin e-mail la înregistrare, valabil 15 min) → `{email_verified:true, user: UserPrivate}`; greșit/expirat/după 5 încercări → 422 `fields.code` „Cod invalid sau expirat”; deja verificat → 200 |
| POST | `/auth/resend-verification` | ✓ | → `{ok:true, email_verified:false, expires_in:900}` (cod nou, încercări resetate); max 1/min/user → 429 `rate_limited` (+`Retry-After`); deja verificat → `{ok:true, email_verified:true}` |
| GET | `/categories` | – | arbore: `{items:[{id,name,slug,icon,sort_order,children:[...]}]}` |
| GET | `/listings` | opț. | Căutare. Query: `q, category_id (include subcategorii), min_price, max_price, condition, accepts_offers, city, lat, lng, radius_km, sort (newest|price_asc|price_desc|nearest|popular), page, per_page, user_id, promoted`. Doar `status=active` pentru public. |
| GET | `/listings/:id` | opț. | Incrementează `views_count` (nu pentru proprietar). Anunțurile `active`, `reserved` și `sold` sunt publice (linkuri partajate, conversații); celelalte (ciornă, expirat, eliminat…) doar proprietarului/adminului. `?lat&lng` → `distance_km`. Autentificat → `seller.phone` |
| GET | `/listings/:id/similar` | – | 6 anunțuri din aceeași categorie |
| POST | `/listings` | ✓ | `{title, description, category_id, price, currency?, condition, accepts_offers, city, area?, lat?, lng?, specs:[{key,value}], captcha_token, status?("draft"|"active")}` → Listing. **`captcha_token` obligatoriu** când status≠draft și captcha e activat; verificat la Google `siteverify` → altfel 400 `captcha_failed`. Cu `REQUIRE_VERIFIED_EMAIL=true` contul trebuie să aibă e-mailul verificat → altfel 403 `email_not_verified`. |
| PUT | `/listings/:id` | proprietar | aceleași câmpuri; `status` poate fi `draft`/`active`. **Prima publicare a unei ciorne** (`status:"active"` pe un anunț fără `published_at`) cere `captcha_token` (altfel 400 `captcha_failed`) |
| DELETE | `/listings/:id` | proprietar/admin | soft delete |
| POST | `/listings/:id/images` | proprietar | multipart `files[]` (jpg/png/webp, max 8 MB fiecare, max 10 total) → `{images:[...]}` |
| DELETE | `/listings/:id/images/:imageId` | proprietar | |
| PUT | `/listings/:id/images/order` | proprietar | `{image_ids:[...]}` |
| PATCH | `/listings/:id/status` | proprietar | `{status: active|reserved|sold|draft, buyer_id?, captcha_token?}`; `sold` creează `transactions` (suma = oferta acceptată a cumpărătorului, dacă există) și setează conversația pe `sold`; `active` pe o ciornă nepublicată niciodată cere `captcha_token` (reactivarea unui anunț dezactivat/expirat nu) |
| POST | `/listings/:id/report` | ✓ | `{reason, details?}`; propriul anunț → 403 |
| GET | `/users/me/listings` | ✓ | `?status=` toate anunțurile proprii (orice status) → paginat + `counts:{active,draft,pending,reserved,sold,expired,removed}` |
| GET | `/users/me/stats` | ✓ | `{active_listings, sold, rating, reviews_count, total_views, offers_received_pending, unread_messages}` |
| GET | `/users/me/transactions` | ✓ | `{items:[{id, listing:{...}, role: buy|sell, amount, amount_label, other_user, created_at}]}` |
| GET | `/users/me/blocks` | ✓ | `{items:[User public]}` – utilizatorii blocați de apelant (cei mai recenți primii) |
| POST | `/users/:id/block` | ✓ | → `{user_id, blocked:true}` (idempotent); pe sine → 422 `fields.id`; inexistent → 404 |
| DELETE | `/users/:id/block` | ✓ | → `{user_id, blocked:false}` (idempotent) |
| GET | `/users/:id` | – | User public + stats |
| GET | `/users/:id/listings` | – | anunțuri active ale userului |
| GET | `/users/:id/reviews` | – | `{items:[{id, rating, comment, reviewer: User, listing_title, created_at}], average, total}` |
| POST | `/users/:id/reviews` | ✓ | `{rating, comment, listing_id?}` – nu îți poți da review singur (422); doar dacă ai o conversație sau o tranzacție cu vânzătorul (altfel 403); 1 review/reviewer/listing (409) |
| GET | `/favorites` | ✓ | listă paginată de Listing (cu `old_price`/`price_drop_label` dacă prețul a scăzut de la salvare) |
| POST | `/favorites/:listingId` | ✓ | idempotent → `{listing_id, is_favorite, favorites_count}` (idem `DELETE`) |
| DELETE | `/favorites/:listingId` | ✓ | |
| GET | `/saved-searches` | ✓ | `{items:[{..., filters_label ("Sub 1 500 lei · până la 5 km · Cluj-Napoca"), new_count}], total, new_total}` |
| POST | `/saved-searches` | ✓ | `{query?, category_id?, min_price?, max_price?, condition?, accepts_offers?, city?, lat?, lng?, radius_km?, alerts_enabled}` |
| PATCH | `/saved-searches/:id` | ✓ | orice câmp (ex. `alerts_enabled`) |
| DELETE | `/saved-searches/:id` | ✓ | |
| POST | `/saved-searches/:id/seen` | ✓ | setează `last_seen_at=now` |
| GET | `/conversations` | ✓ | `?role=buy|sell` (implicit toate) sortate după `last_message_at` desc → paginat (`per_page` max 100) + `counts:{buy, sell, buy_unread, sell_unread}`; exclude conversațiile cu utilizatori blocați de apelant |
| POST | `/conversations` | ✓ | `{listing_id}` → găsește sau creează (buyer = apelant; proprietarul nu poate deschide cu sine); blocaj în oricare sens → 403 `{error:{code:"blocked", message:"Nu poți contacta acest utilizator"}}` |
| GET | `/conversations/:id` | participant | Conversation + `is_blocked` (apelantul l-a blocat pe celălalt), `blocked_by_other` |
| GET | `/conversations/:id/messages` | participant | `?after_id=&before_id=&limit=50` → `{items (crescător după id), has_more}`; fără `after_id` întoarce **ultimele** `limit` mesaje (`has_more` = există mai vechi, se cer cu `before_id`) |
| POST | `/conversations/:id/messages` | participant | `{text}` → Message; actualizează `last_message_*`, unread al celuilalt, notificare; blocaj → 403 `blocked` |
| POST | `/conversations/:id/read` | participant | marchează citite |
| POST | `/conversations/:id/offers` | participant | `{amount}` → Offer + `message` (mesajul `offer` creat) + `conversation_status`; ofertele `pending` anterioare ale aceluiași user devin `countered`. Același format îl întorc accept/decline/counter. Blocaj → 403 `blocked` (și la `counter`) |
| POST | `/offers/:id/accept` | destinatar | status `accepted`, conversația → `reserved`, listing → `reserved`, mesaj sistem „Ofertă acceptată · 1 900 lei” |
| POST | `/offers/:id/decline` | destinatar | status `declined` |
| POST | `/offers/:id/counter` | destinatar | `{amount}` → oferta veche `countered`, ofertă nouă de la destinatar |
| GET | `/notifications` | ✓ | paginat, `unread_count` în răspuns |
| POST | `/notifications/:id/read` | ✓ | |
| POST | `/notifications/read-all` | ✓ | |
| GET | `/cities` | – | `{items:[{name, county, lat, lng}]}` ~40 orașe mari din România (hardcodat) |
| GET | `/pages` | – | `{items:[{slug, title, sort_order}]}` – doar paginile publicate, după `sort_order` |
| GET | `/pages/:slug` | – | `{slug, title, body (Markdown), updated_at}`; inexistentă sau nepublicată → 404 |

Expirare: un job periodic (`EXPIRY_JOB_INTERVAL`, implicit 1h) trece anunțurile `active` cu `expires_at` depășit în
`expired` și trimite notificarea `listing` „Anunțul «…» a expirat. Îl poți reactiva din Anunțurile mele.”; cu 3 zile
înainte trimite „Anunțul «…» expiră în N zile” (o dată pentru fiecare `expires_at`). `data` = `{listing_id, event, days?}`.

Rate limit: `POST /auth/*` 10/min/IP, `POST /listings` 20/oră/user, `POST /auth/resend-verification` 1/min/user. Uploadurile se servesc la
`/uploads/<path>` (director `UPLOAD_DIR`, implicit `./data/uploads`). URL-urile din API sunt absolute
(`PUBLIC_BASE_URL` + path).

### 3.2 Admin (`/api/v1/admin`, rol `admin`)

- `GET /stats/overview` → `{users_total, users_new_7d, listings_total, listings_active, listings_new_7d, listings_sold, conversations_total, messages_total, offers_total, offers_accepted, reports_open, reviews_total, transactions_total, transactions_volume, views_total, top_categories:[{category, count}], latest_listings:[...], latest_users:[...]}`
- `GET /stats/timeseries?metric=users|listings|messages|offers|transactions&days=30` → `{points:[{date:"2026-10-01", value: 12}]}`
- Manager generic pentru fiecare tabelă: `users, listings, categories, listing_images, listing_specs, favorites, saved_searches, conversations, messages, offers, reviews, reports, transactions, notifications, pages, refresh_tokens, password_resets`:
  - `GET /<table>?page&per_page&q&sort&order&<câmp>=valoare` (q = căutare text pe câmpurile relevante; filtre egalitate pe câmpuri simple; include `deleted` soft-șterse dacă `include_deleted=1`). Excepție: `GET /listings?category_id=X` include și subcategoriile lui X (toți descendenții).
  - `GET /<table>/:id`, `POST /<table>`, `PATCH /<table>/:id`, `DELETE /<table>/:id` (`?hard=1` pentru ștergere definitivă)
  - `GET /schema` → descrierea coloanelor fiecărei tabele (`{tables:{users:{columns:[{name,type,editable,enum:[...]?}]}}}`) ca admin-ul să poată genera formulare.
- Fotografiile unui anunț (orice anunț, inclusiv soft-șters; aceleași reguli ca rutele publice):
  - `POST /listings/:id/images` – multipart `files[]` (jpg/png/webp, max 8 MB fiecare, max 10 total) → 201 `{images:[{id,url,sort_order,width,height}]}`
  - `DELETE /listings/:id/images/:imageId` – șterge rândul și fișierul → `{images:[...]}`
  - `PUT /listings/:id/images/order` – `{image_ids:[...]}` (toate imaginile, o singură dată; prima = copertă) → `{images:[...]}`
- Acțiuni: `POST /users/:id/ban`, `/users/:id/unban`, `/users/:id/make-admin`, `/listings/:id/approve` (pending→active), `/listings/:id/remove`, `/listings/:id/promote` (toggle), `/reports/:id/resolve`, `/reports/:id/dismiss`.
- Adminul se autentifică prin același `POST /auth/login`; `GET /auth/me` trebuie să întoarcă `role: "admin"`.

---

## 4. Backend – structură

```
backend/
  cmd/server/main.go        # pornește API (PORT, implicit 8080)
  cmd/seed/main.go          # populează DB: admin, categorii, 6 useri demo, ~30 anunțuri demo cu imagini generate
  internal/config           # env: PORT, DB_DRIVER(sqlite|postgres), DB_DSN, JWT_SECRET, PUBLIC_BASE_URL,
                            #      UPLOAD_DIR, RECAPTCHA_SITE_KEY, RECAPTCHA_SECRET_KEY, CAPTCHA_ENABLED, CORS_ORIGINS, ADMIN_DIR
  internal/db               # conectare GORM + AutoMigrate
  internal/models           # toate structurile din §2
  internal/auth             # jwt, hashing bcrypt, middleware RequireAuth / OptionalAuth / RequireAdmin
  internal/captcha          # verificare reCAPTCHA (siteverify) + pagină HTML
  internal/httpx            # răspunsuri standard, erori, paginare, validare
  internal/storage          # salvare fișiere local (+ interfață pentru S3 ulterior), resize opțional
  internal/handlers/<modul> # auth, categories, listings, favorites, searches, users, chat, admin, notifications
  internal/server/router.go # construiește *gin.Engine, înregistrează modulele, CORS, static /uploads, /admin (ADMIN_DIR)
  internal/testutil         # DB sqlite in-memory + helper-e pentru teste
  .env.example, Dockerfile, Makefile
```

Module Go: `sevinde` (ex. `import "sevinde/internal/models"`). Teste: `go test ./...` cu SQLite in-memory.
Captcha în dev: `.env.example` conține cheile de test Google (`6LeIxAcTAAAAAJcZVRqyHh71UMIEGNQ_MXjiZKhI` /
`6LeIxAcTAAAAAGG-vFI1TnRWxMZNFuojJ4WifJWe`) care trec întotdeauna. `CAPTCHA_ENABLED=false` sare verificarea.
Cont admin seed: `admin@sevinde.ro` / `Admin123!`. User demo: `ioana@sevinde.ro` / `Parola123!` (și `radu@`, `andrei@`, `ana@`, `mihai@`, `elena@`).

---

## 5. Aplicația mobilă – ecrane (toate din design, 1:1 ca layout)

Structură: `mobile/lib/` → `app/` (router, theme, tokens), `core/` (api client Dio, auth storage, formatters),
`features/<nume>/` (data: repository; presentation: screens, widgets; providers Riverpod). Stare: `flutter_riverpod`.
Navigare: `go_router` cu shell cu bara de jos (5 taburi). Teme: light/dark din tokens, comutabile din Cont,
persistate (`shared_preferences`). Format preț: `fmt(850) = "850 lei"`, `1200 → "1 200 lei"`.

1. **Onboarding/Auth**: Login, Înregistrare, Parolă uitată. Ecranele publice (Acasă, căutare, anunț, profil vânzător) merg fără cont; acțiunile (favorite, mesaj, ofertă, publică) cer autentificare → redirect la Login apoi înapoi.
2. **Acasă** (`home`): header logo + selector oraș/rază (sheet cu lista `/cities` + rază 5/10/25/50 km + „toată țara”) + clopoțel (căutări salvate, badge = suma `new_count`); bară de căutare pastilă cu buton filtre; card categorii 4×2 (iconițe SVG din `/categories`); card „Căutări salvate” (cele cu noutăți, buton „Toate (n)”); card „Aproape de tine” cu hartă mică (flutter_map + OSM, pin-uri cu preț) → Rezultate pe hartă; „Recomandate pentru tine” grilă 2 coloane (`sort=popular`).
3. **Rezultate** (`results`): bară căutare cu back + text + ×; butoane Filtre (sheet complet: categorie, preț min/max, stare, distanță, acceptă oferte), Sortare (ciclic: Cele mai noi / Preț crescător / Cele mai apropiate), Salvează (creează saved search; după salvare banner „Căutare salvată. Primești notificare la fiecare anunț nou.”); chips de filtre rapide; contor „N REZULTATE · CLUJ-NAPOCA, 5 KM”; comutator listă / grilă / hartă; paginare infinită; gol → „Niciun rezultat…”. Harta: flutter_map, pin-uri etichetate cu prețul, card jos pentru pin selectat.
4. **Anunț** (`listing/:id`): galerie foto swipe cu contor „1 / 6”, back / share (share_plus) / inimă; preț 30px + badge „Acceptă oferte”; titlu; locație + distanță; „Publicat azi, 10:24 · 312 vizualizări”; card Specificații (rânduri cheie/valoare + Stare); Descriere; Vânzător (avatar inițiale, nume, verificat, grid ★ rating / vânzări / timp răspuns, „Vezi profilul și alte anunțuri”); Locație (hartă cu cerc aproximativ); „ID SV-… · Raportează anunțul” (sheet cu motive). Bară jos: telefon (afișează numărul dacă e autentificat, altfel toast), „Mesaj” (deschide conversația), „Fă o ofertă” (sheet). Dacă e anunțul meu: butoane Editează / Marchează vândut / Șterge în loc de bara de contact.
5. **Publică** (`publish`): header „Anunț nou” + × + „Salvează ciorna”; bară progres %; Fotografii (grid 4, „Adaugă” din galerie/cameră, max 10, prima = copertă, reordonare prin long-press opțional); Detalii (Titlu cu contor /80 și hint „Minim 16 caractere”, Categorie – picker în 2 pași rădăcină › sub, Stare segment Nou/Ca nou/Utilizat); Preț (lei) + toggle „Accept oferte în chat”; Descriere; Locație (oraș + zonă, „Schimbă”); Specificații (listă cheie/valoare, adaugă rând). Butoane „Previzualizează” (deschide ecranul Anunț în mod preview) și „Publică” → deschide **captcha** (WebView la `GET /captcha`, primește tokenul pe canalul JS `Captcha`; dacă `/captcha/config.enabled=false` sare pasul) → `POST /listings` → upload imagini → toast „Anunț publicat.” → navighează la anunț. Același ecran pentru editare (`publish?id=`).
6. **Salvate** (`favs`): titlu „Salvate”, taburi „Anunțuri (n)” / „Căutări (n)”. Anunțuri: rânduri cu preț vechi tăiat + badge „Preț redus cu X lei” când există, inimă pentru eliminare. Căutări: query, filtre, „Notificări: imediat / oprite” cu switch, badge „3 noi”, swipe pentru ștergere, tap → Rezultate cu filtrele respective (+ marchează `seen`).
7. **Mesaje** (`chats`): taburi „Cumpăr (n)” / „Vând (n)” (punct verde dacă există neread); rânduri cu copertă, nume, timp, titlu · preț, badge ofertă (Contraofertă / Ofertă trimisă / Acceptată / Vândut), ultimul mesaj, bulină neread.
8. **Conversație** (`conv/:id`): header cu back, avatar + nume vânzător/cumpărător, „★ 4,9 · răspunde de obicei în 1 oră”, meniu ··· (Vezi anunțul, Vezi profilul, Marchează vândut (vânzător), Raportează); bandă cu anunțul + status (Disponibil / Ofertă trimisă / Contraofertă primită / Rezervat pentru tine / În negociere / Vândut); listă mesaje: text (bule), sistem (pastilă verde), oferte (card 240px: „OFERTA TA” / „CONTRAOFERTĂ VÂNZĂTOR”, sumă 22px, status, butoane Refuză / Acceptă pentru destinatar + Contraofertă); separator „AZI”; bară jos: buton „Ofertă” (sheet), input „Scrie un mesaj”, buton trimite. Polling la 4 s pentru mesaje noi (`after_id`), marcare citit la deschidere.
9. **Sheet ofertă**: „Preț cerut”, stepper −/+ (pas 10 sub 1 000, 50 peste), butoane rapide −5% −10% −15%, text „Vânzătorul poate accepta, refuza sau trimite o contraofertă. Oferta expiră în 48 de ore.”, „Trimite oferta · 1 900 lei”.
10. **Cont** (`account`): titlu „Cont”, avatar inițiale, nume, „email · membru din 2022”, „Profil public”; grid 4 statistici (active / vândute / rating / vizualizări); secțiunea ANUNȚURI: Anunțurile mele (cu status filter: active, ciorne, rezervate, vândute, expirate), Oferte primite (badge), Căutări salvate, Istoric tranzacții; SETĂRI: Temă (segment Luminoasă/Întunecată), Notificări (ecran cu listă notificări in-app), Date personale și securitate (editare profil + schimbare parolă), Ajutor (pagină statică), Deconectare (roșu).
11. **Profil vânzător** (`seller/:id`): header „Profil vânzător”, avatar, nume, „zonă · din 2021”, verificat; grid rating/vânzări/timp răspuns; „Evaluări recente” (+ „Toate” → listă completă + buton „Lasă o evaluare” dacă ai cumpărat de la el); „Anunțuri active (n)”.
12. **Anunțurile mele**: listă proprie cu status chip, acțiuni rapide (editează, marchează vândut → alege cumpărătorul dintre conversații, dezactivează, șterge).

Config API: `--dart-define=API_BASE_URL=http://localhost:8080` (Android emulator: `http://10.0.2.2:8080`). Teste:
`flutter analyze` curat și teste widget pentru formatare preț, card de anunț, flux login (cu client mock).

---

## 6. Admin – pagini

Login (doar role admin) → layout cu sidebar (AppShell): **Dashboard** (carduri KPI + grafice linie
useri/anunțuri/mesaje pe 30 zile + bar top categorii + tabele „ultimele anunțuri / useri”),
**Utilizatori** (tabel cu căutare, filtre rol/status, acțiuni ban/unban/make-admin, editare, ștergere),
**Anunțuri** (tabel cu imagini, filtre status/categorie – arbore părinte › copil, o categorie părinte include
subcategoriile –, approve/remove/promote, editare, preview cu secțiunea „Fotografii”: upload drag & drop, ștergere cu
confirmare, mutare stânga/dreapta, prima = copertă),
**Pagini** (termeni, confidențialitate, ajutor, despre: editare Markdown într-un Textarea mare cu comutator
Editare/Previzualizare, previzualizare randată și sanitizată – `marked` + `dompurify` – în drawer, publică/ascunde),
**Categorii** (arbore cu adăugare/editare/ștergere/ordine), **Rapoarte** (resolve/dismiss, link la anunț),
**Conversații & Mesaje**, **Oferte**, **Recenzii**, **Căutări salvate**, **Tranzacții**, **Notificări**,
**Imagini anunțuri**, **Specificații**, **Favorite**, **Refresh tokens** — toate pe un component generic
`TableManager` construit din `GET /admin/schema` (coloane, tipuri, enumuri) cu paginare server-side,
sortare, căutare, formular de creare/editare (Modal), confirmare ștergere. Temă light/dark. Build-ul
(`admin/dist`) e servit de backend la `/admin` când `ADMIN_DIR` e setat; în dev Vite proxy `/api` → `:8080`.
