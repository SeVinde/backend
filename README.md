<div align="center">

<img src="docs/images/logo.png" width="96" height="96" alt="SeVinde">

# SeVinde — API

Backend-ul aplicației de anunțuri gratuite SeVinde: REST API în Go pentru aplicația mobilă și panoul de administrare.

Platforma: **[sevinde.app](https://sevinde.app)**

[![CI](https://github.com/SeVinde/backend/actions/workflows/ci.yml/badge.svg)](https://github.com/SeVinde/backend/actions/workflows/ci.yml)
[![Licență: AGPL-3.0](https://img.shields.io/badge/licen%C8%9B%C4%83-AGPL--3.0-0B7A55)](LICENSE)
[![Go 1.24](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Docker](https://img.shields.io/badge/Docker-compose-2496ED?logo=docker&logoColor=white)](docker-compose.yml)

[Backend](https://github.com/SeVinde/backend) · [Admin](https://github.com/SeVinde/admin) · [Mobile](https://github.com/SeVinde/mobile)

</div>

## Arhitectură

```mermaid
flowchart LR
    mobile["Aplicația mobilă<br/>Flutter · SeVinde/mobile"]
    admin["Panoul admin<br/>React · SeVinde/admin"]
    caddy["Cloudflare + nginx<br/>(producție)"]
    api["API Go<br/>Gin · /api/v1"]
    db[("SQLite (local)<br/>PostgreSQL (Docker)")]
    uploads[["uploads/<br/>imagini anunțuri"]]
    recaptcha(["Google reCAPTCHA"])

    mobile -->|HTTPS / JSON| caddy
    admin -->|/admin| caddy
    caddy --> api
    api --> db
    api --> uploads
    api -.->|verificare token| recaptcha
```

Local, aplicația mobilă și adminul (Vite, proxy) vorbesc direct cu API-ul pe `:8080`; în producție, Cloudflare și nginx fac
reverse proxy spre containerul API, care servește și build-ul adminului la `/admin`.

## Funcționalități

- **Conturi:** înregistrare, login cu JWT + refresh token, verificare e-mail, resetare parolă, utilizatori blocați.
- **Anunțuri:** CRUD, ciorne, până la 10 imagini (redimensionate), căutare text, filtre (categorie, preț, stare,
  oferte), rază geografică în jurul unui oraș, sortare, anunțuri similare, raportare.
- **Publicare protejată** de Google reCAPTCHA v2 (pagina `/api/v1/captcha` pentru WebView-ul mobil) și rate limiting.
- **Favorite și căutări salvate** cu notificări pentru anunțuri noi; joburi periodice (expirare, notificări).
- **Mesaje și oferte:** conversații pe anunț, oferte / contraoferte, tranzacții și evaluări.
- **Administrare:** moderare anunțuri și utilizatori, rapoarte, categorii, pagini statice (termeni, confidențialitate, ajutor).
- **Cod sursă (AGPL, secțiunea 13):** `GET /api/v1/source` și headerul `X-Source-Code` pe fiecare răspuns.

### Exemplu de cerere

```bash
curl 'http://localhost:8080/api/v1/listings?q=iphone&per_page=1'
```

```json
{
  "items": [
    {
      "id": 3,
      "title": "iPhone 13, 128 GB, baterie 89%",
      "price": 2100,
      "currency": "RON",
      "city": "Cluj-Napoca",
      "area": "Zorilor",
      "condition": "used",
      "accepts_offers": true,
      "cover_url": "http://localhost:8080/uploads/listings/3/75856f25-….png",
      "seller": { "id": 3, "name": "Radu Ionescu", "email_verified": true, "…": "…" },
      "…": "…"
    }
  ],
  "page": 1,
  "per_page": 1,
  "total": 1
}
```

Erorile au forma `{"error": {"code": "not_found", "message": "…"}}`.

## Tehnologii

| Componentă | Director | Tehnologii |
|---|---|---|
| API | [`backend/`](backend/) | Go 1.24, Gin, GORM (SQLite implicit, PostgreSQL în Docker) |
| Admin | `admin/` ← [SeVinde/admin](https://github.com/SeVinde/admin) | React 18, TypeScript, Vite, Mantine 7 |
| Mobil | `mobile/` ← [SeVinde/mobile](https://github.com/SeVinde/mobile) | Flutter 3, Riverpod, go_router, flutter_map |

## Pornire rapidă

### Local, fără Docker

Adminul și aplicația mobilă se clonează în folderul acestui repo (ambele foldere sunt ignorate de git):

```bash
git clone https://github.com/SeVinde/backend.git SeVinde && cd SeVinde
git clone https://github.com/SeVinde/admin.git admin
git clone https://github.com/SeVinde/mobile.git mobile
```

```bash
# 1. API (SQLite, port 8080) + date demo
cd backend && cp .env.example .env && make seed && make run

# 2. Admin (http://localhost:5173/admin, proxy către :8080)
cd admin && npm install && npm run dev
```

Aplicația mobilă se pornește după [README-ul ei](https://github.com/SeVinde/mobile#readme).

### Cu Docker (PostgreSQL + API + admin servit la /admin; necesită `admin/` clonat)

```bash
docker compose up --build
```

API: http://localhost:8080/api/v1 · Admin: http://localhost:8080/admin · Health: http://localhost:8080/healthz

### Conturi demo (după seed)

| Rol | Email | Parolă |
|---|---|---|
| Admin | admin@sevinde.ro | Admin123! |
| Utilizator | ioana@sevinde.ro (și radu@, andrei@, ana@, mihai@, elena@) | Parola123! |

### reCAPTCHA

`.env.example` conține cheile de test Google (trec întotdeauna). Pentru producție creează chei reCAPTCHA v2
(„I'm not a robot”) la https://www.google.com/recaptcha/admin și setează `RECAPTCHA_SITE_KEY` /
`RECAPTCHA_SECRET_KEY`. `CAPTCHA_ENABLED=false` dezactivează verificarea (doar pentru dezvoltare).

## Structură

```
backend/
  cmd/server/               punctul de intrare al API-ului
  cmd/seed/                 date demo (utilizatori, anunțuri, conversații)
  internal/
    server/                 engine-ul Gin: CORS, /healthz, /uploads, /admin (SPA), modulele /api/v1
    handlers/<modul>/       auth, listings, categories, cities, favorites, searches, chat, notifications,
                            users, pages, captcha, source (AGPL), admin – fiecare cu Register(api, deps)
    models/ db/ config/     modelele GORM, conexiunea, configurarea din .env
    auth/ ratelimit/        JWT, limitare de rată
    images/ storage/        procesarea imaginilor, stocarea fișierelor încărcate
    search/ geo/            căutarea anunțurilor, distanțe
    jobs/ notify/ mailer/   joburi periodice, notificări, e-mail (SMTP)
    serialize/ httpx/       formatul JSON al răspunsurilor și al erorilor
    testutil/               server de test (SQLite în memorie)
  Dockerfile                imaginea API + admin
deploy/                     deploy.sh, nginx-sevinde.conf, env.prod.example
docker-compose.yml          PostgreSQL + API (+ docker-compose.prod.yml pentru server)
```

## Build / Deploy

### Comenzi de la rădăcină (`Makefile`)

| Țintă | Ce face |
|---|---|
| `make test` | `go test -race ./...` + `vitest` (admin) |
| `make lint` | `gofmt -l` + `go vet`, `eslint` |
| `make build` | binarele Go (`backend/bin`), `admin/dist` |
| `make dev-backend` / `make dev-admin` | API pe :8080 / Vite pe :5173 |
| `make seed` | date demo în baza locală |
| `make docker-up` | `docker compose up --build` |
| `make ci` | lint + test + build, aproximează pipeline-ul CI |

`make help` listează toate țintele.

### CI (GitHub Actions)

`.github/workflows/ci.yml` rulează la push (main/master) și la pull request, doar pentru părțile
modificate (`dorny/paths-filter`; `workflow_dispatch` rulează tot). Adminul are CI-ul lui în SeVinde/admin.

| Job | Pași |
|---|---|
| `backend` | Go 1.24 (`GOTOOLCHAIN=local`), `gofmt -l` gol, `go vet`, `go test -race`, `go build` |
| `docker` | clonează SeVinde/admin în `admin/`, apoi `docker build -f backend/Dockerfile .` (fără push, cache GHA) |
| `summary` | tabel cu rezultatele în rezumatul rulării; eșuează dacă vreun job a eșuat |

Local, sintaxa workflow-ului se verifică cu `actionlint` (`brew install actionlint`).

### Android: emulator și imagini

Backend-ul generează URL-uri absolute pentru imagini din `PUBLIC_BASE_URL` (implicit
`http://localhost:8080`), iar în emulator `localhost` este emulatorul însuși, așa că pozele nu se încarcă
doar cu `10.0.2.2`. Varianta simplă: redirecționează portul și folosește `localhost` peste tot.

```bash
adb reverse tcp:8080 tcp:8080
# apoi, în repo-ul mobile: flutter run --dart-define=API_BASE_URL=http://localhost:8080
```

Alternativ, pornește API-ul cu `PUBLIC_BASE_URL=http://10.0.2.2:8080` (dar atunci pozele nu mai merg pe
iOS/web).


### Deploy pe server (sevinde.krakiun.com → 2.31.67.153)

Producția: **https://sevinde.krakiun.com** — API `https://sevinde.krakiun.com/api/v1`, admin
`https://sevinde.krakiun.com/admin`, health `https://sevinde.krakiun.com/healthz`.

- Domeniul trece prin proxy-ul Cloudflare (firewall-ul serverului acceptă 80/443 doar de la Cloudflare).
- nginx (`/etc/nginx/sites-available/sevinde.conf`, copie în [`deploy/nginx-sevinde.conf`](deploy/nginx-sevinde.conf))
  face proxy spre API pe `127.0.0.1:8095`; certificat de origine self-signed în `/etc/ssl/sevinde/` (Cloudflare SSL „Full”).
- Docker Compose (proiect `sevinde`: Postgres + API cu adminul inclus) în `/opt/sevinde`, clonă a acestui repo, cu
  `SeVinde/admin` clonat în `/opt/sevinde/admin`. Configurația: `/opt/sevinde/.env.prod` (vezi
  [`deploy/env.prod.example`](deploy/env.prod.example)).

Redeploy după un push pe `main` (git pull pe server pentru backend + admin, rebuild, ~3 minute):

```bash
./deploy/deploy.sh
```

Prima instalare pe un server nou:

```bash
git clone https://github.com/SeVinde/backend.git /opt/sevinde
git clone https://github.com/SeVinde/admin.git /opt/sevinde/admin
cp /opt/sevinde/deploy/env.prod.example /opt/sevinde/.env.prod   # și completează-l
cp /opt/sevinde/deploy/nginx-sevinde.conf /etc/nginx/sites-available/sevinde.conf  # + certificat, symlink, reload
```

Aplicația mobilă și adminul desktop folosesc `https://sevinde.krakiun.com` (APK-urile construite automat în
[mobile](https://github.com/SeVinde/mobile/releases/tag/latest) folosesc deja această adresă).

## Ecosistem SeVinde

| Repo | Ce conține |
|---|---|
| [SeVinde/backend](https://github.com/SeVinde/backend) | API-ul Go (Gin, GORM, SQLite/PostgreSQL), docker-compose, deploy (acest repo) |
| [SeVinde/admin](https://github.com/SeVinde/admin) | Panoul de administrare (React, TypeScript, Mantine), servit de API la `/admin` |
| [SeVinde/mobile](https://github.com/SeVinde/mobile) | Aplicația mobilă Flutter pentru Android și iOS |

## Licență

SeVinde este software liber, publicat sub [GNU Affero General Public License v3.0](LICENSE)
(`AGPL-3.0-only`), cu termeni suplimentari conform secțiunii 7(b) — vezi [NOTICE](NOTICE):

- **Atribuire.** Copiile și versiunile modificate păstrează în codul sursă și în documentație mențiunea
  „Bazat pe SeVinde — [https://sevinde.app](https://sevinde.app)”, inclusiv linkul.
- **Atribuire în interfață.** Orice versiune cu interfață pentru utilizatori (inclusiv folosită de la
  distanță, prin rețea) afișează mențiunea, cu link funcțional, într-un loc ușor accesibil (ecran „Despre”,
  pagină de informații legale sau subsol).
- **Cod sursă.** Cine modifică programul și îl oferă utilizatorilor prin rețea le pune la dispoziție
  gratuit codul sursă complet al versiunii modificate, sub aceeași licență (secțiunea 13).

Acesta e doar un rezumat; textul în engleză din [NOTICE](NOTICE) și [LICENSE](LICENSE) prevalează.

Pentru secțiunea 13, API-ul expune public `GET /api/v1/source` (licența, mențiunea de atribuire și linkurile
spre codul sursă: [backend](https://github.com/SeVinde/backend), [admin](https://github.com/SeVinde/admin),
[mobile](https://github.com/SeVinde/mobile)), iar fiecare răspuns `/api/v1` are headerul
`X-Source-Code: https://github.com/SeVinde/backend`. Dacă rulezi o versiune modificată, actualizează
linkurile din `backend/internal/handlers/source` spre codul tău.

**Bazat pe SeVinde — [https://sevinde.app](https://sevinde.app)**
