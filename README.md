# SeVinde

[![CI](https://github.com/SeVinde/backend/actions/workflows/ci.yml/badge.svg)](https://github.com/SeVinde/backend/actions/workflows/ci.yml)

Aplicație de anunțuri gratuite (tip OLX) pentru România – API-ul în Go. Panoul de administrare React/Mantine e în
[SeVinde/admin](https://github.com/SeVinde/admin), aplicația mobilă Flutter în [SeVinde/mobile](https://github.com/SeVinde/mobile). Publicarea unui anunț este gratuită, dar protejată de Google reCAPTCHA.

| Componentă | Director | Tehnologii |
|---|---|---|
| API | [`backend/`](backend/) | Go 1.24, Gin, GORM (SQLite implicit, PostgreSQL în Docker) |
| Admin | `admin/` ← [SeVinde/admin](https://github.com/SeVinde/admin) | React 18, TypeScript, Vite, Mantine 7 |
| Mobil | `mobile/` ← [SeVinde/mobile](https://github.com/SeVinde/mobile) | Flutter 3, Riverpod, go_router, flutter_map |

## Pornire rapidă (local, fără Docker)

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

## Pornire cu Docker (PostgreSQL + API + admin servit la /admin; necesită `admin/` clonat)

```bash
docker compose up --build
```

API: http://localhost:8080/api/v1 · Admin: http://localhost:8080/admin · Health: http://localhost:8080/healthz

## Conturi demo (după seed)

| Rol | Email | Parolă |
|---|---|---|
| Admin | admin@sevinde.ro | Admin123! |
| Utilizator | ioana@sevinde.ro (și radu@, andrei@, ana@, mihai@, elena@) | Parola123! |

## reCAPTCHA

`.env.example` conține cheile de test Google (trec întotdeauna). Pentru producție creează chei reCAPTCHA v2
(„I'm not a robot”) la https://www.google.com/recaptcha/admin și setează `RECAPTCHA_SITE_KEY` /
`RECAPTCHA_SECRET_KEY`. `CAPTCHA_ENABLED=false` dezactivează verificarea (doar pentru dezvoltare).

## Comenzi de la rădăcină (`Makefile`)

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

## CI (GitHub Actions)

`.github/workflows/ci.yml` rulează la push (main/master) și la pull request, doar pentru părțile
modificate (`dorny/paths-filter`; `workflow_dispatch` rulează tot). Adminul are CI-ul lui în SeVinde/admin.

| Job | Pași |
|---|---|
| `backend` | Go 1.24 (`GOTOOLCHAIN=local`), `gofmt -l` gol, `go vet`, `go test -race`, `go build` |
| `docker` | clonează SeVinde/admin în `admin/`, apoi `docker build -f backend/Dockerfile .` (fără push, cache GHA) |
| `summary` | tabel cu rezultatele în rezumatul rulării; eșuează dacă vreun job a eșuat |

Local, sintaxa workflow-ului se verifică cu `actionlint` (`brew install actionlint`).

## Android: emulator și imagini

Backend-ul generează URL-uri absolute pentru imagini din `PUBLIC_BASE_URL` (implicit
`http://localhost:8080`), iar în emulator `localhost` este emulatorul însuși, așa că pozele nu se încarcă
doar cu `10.0.2.2`. Varianta simplă: redirecționează portul și folosește `localhost` peste tot.

```bash
adb reverse tcp:8080 tcp:8080
# apoi, în repo-ul mobile: flutter run --dart-define=API_BASE_URL=http://localhost:8080
```

Alternativ, pornește API-ul cu `PUBLIC_BASE_URL=http://10.0.2.2:8080` (dar atunci pozele nu mai merg pe
iOS/web).


## Deploy pe server (162.55.47.131)

API-ul rulează în Docker (Postgres + Go, admin inclus) în `/opt/sevinde`, pe `127.0.0.1:8095`, expus de Caddy
(containerul `chatapp-caddy-1`, config în `/srv/dialog/src/Caddyfile`, blocul „SEVINDE”) la:

- API: `http://162.55.47.131/api/v1` · Admin: `http://162.55.47.131/admin` · Health: `http://162.55.47.131/healthz`
- Același bloc Caddy răspunde și pentru `sevinde.krakiun.com` / `sevinde-api.krakiun.com` dacă se adaugă DNS-ul în Cloudflare.

Redeploy după modificări (rsync al folderului local, cu `admin/` inclus, + rebuild, ~3 minute):

```bash
./deploy/deploy.sh root@162.55.47.131
```

Configurația de producție stă în `/opt/sevinde/.env.prod` pe server (vezi [`deploy/env.prod.example`](deploy/env.prod.example)).
Aplicația mobilă se conectează la server cu `--dart-define=API_BASE_URL=http://162.55.47.131` (APK-urile construite
automat în [mobile](https://github.com/SeVinde/mobile/releases/tag/latest) folosesc deja această adresă).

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
