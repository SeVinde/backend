# SeVinde

[![CI](https://github.com/OWNER/SeVinde/actions/workflows/ci.yml/badge.svg)](https://github.com/OWNER/SeVinde/actions/workflows/ci.yml)
<!-- Înlocuiește OWNER cu utilizatorul/organizația GitHub după ce adaugi remote-ul. -->

Aplicație de anunțuri gratuite (tip OLX) pentru România: backend Go, aplicație mobilă Flutter și panou
de administrare React/Mantine. Publicarea unui anunț este gratuită, dar protejată de Google reCAPTCHA.

| Componentă | Director | Tehnologii |
|---|---|---|
| API | [`backend/`](backend/) | Go 1.24, Gin, GORM (SQLite implicit, PostgreSQL în Docker) |
| Mobil | [`mobile/`](mobile/) | Flutter 3, Riverpod, go_router, flutter_map |
| Admin | [`admin/`](admin/) | React 18, TypeScript, Vite, Mantine 7 |
| Spec | [`docs/SPEC.md`](docs/SPEC.md) | model de date, API, ecrane, design tokens |
| Design | [`design/`](design/) | prototipul „Runda 3: verde, modernizat” |

## Pornire rapidă (local, fără Docker)

```bash
# 1. API (SQLite, port 8080) + date demo
cd backend && cp .env.example .env && make seed && make run

# 2. Admin (http://localhost:5173/admin, proxy către :8080)
cd admin && npm install && npm run dev

# 3. Mobil (simulator iOS / emulator Android)
cd mobile && flutter pub get && flutter run --dart-define=API_BASE_URL=http://localhost:8080
#   Android emulator: --dart-define=API_BASE_URL=http://10.0.2.2:8080
```

## Pornire cu Docker (PostgreSQL + API + admin servit la /admin)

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
| `make test` | `go test -race ./...` + `vitest` (admin) + `flutter test` |
| `make lint` | `gofmt -l` + `go vet`, `eslint`, `flutter analyze --fatal-infos` |
| `make build` | binarele Go (`backend/bin`), `admin/dist`, APK debug |
| `make dev-backend` / `make dev-admin` | API pe :8080 / Vite pe :5173 |
| `make seed` | date demo în baza locală |
| `make docker-up` | `docker compose up --build` |
| `make ci` | lint + test + build, aproximează pipeline-ul CI |

`make help` listează toate țintele.

## CI (GitHub Actions)

`.github/workflows/ci.yml` rulează la push (main/master) și la pull request, doar pentru componentele
modificate (`dorny/paths-filter`; `workflow_dispatch` rulează tot):

| Job | Pași |
|---|---|
| `backend` | Go 1.24 (`GOTOOLCHAIN=local`), `gofmt -l` gol, `go vet`, `go test -race`, `go build` |
| `admin` | Node 22, `npm ci`, lint, test, build → artefact `admin-dist` |
| `mobile` | Flutter stable + Java 17, `pub get`, `analyze --fatal-infos`, `test`, `build apk --debug` → artefact `sevinde-debug-apk` |
| `docker` | `docker build -f backend/Dockerfile .` (fără push, cache GHA) |
| `summary` | tabel cu rezultatele în rezumatul rulării; eșuează dacă vreun job a eșuat |

Local, sintaxa workflow-ului se verifică cu `actionlint` (`brew install actionlint`).

## Android: emulator și imagini

Backend-ul generează URL-uri absolute pentru imagini din `PUBLIC_BASE_URL` (implicit
`http://localhost:8080`), iar în emulator `localhost` este emulatorul însuși, așa că pozele nu se încarcă
doar cu `10.0.2.2`. Varianta simplă: redirecționează portul și folosește `localhost` peste tot.

```bash
adb reverse tcp:8080 tcp:8080
cd mobile && flutter run --dart-define=API_BASE_URL=http://localhost:8080
```

Alternativ, pornește API-ul cu `PUBLIC_BASE_URL=http://10.0.2.2:8080` (dar atunci pozele nu mai merg pe
iOS/web). Build-ul debug are ~180 MB (toate ABI-urile + kernel JIT); dacă emulatorul nu are spațiu,
`flutter build apk --profile --target-platform android-arm64` dă un APK de ~35 MB.


## Deploy pe server (162.55.47.131)

API-ul rulează în Docker (Postgres + Go, admin inclus) în `/opt/sevinde`, pe `127.0.0.1:8095`, expus de Caddy
(containerul `chatapp-caddy-1`, config în `/srv/dialog/src/Caddyfile`, blocul „SEVINDE”) la:

- API: `http://162.55.47.131/api/v1` · Admin: `http://162.55.47.131/admin` · Health: `http://162.55.47.131/healthz`
- Același bloc Caddy răspunde și pentru `sevinde.krakiun.com` / `sevinde-api.krakiun.com` dacă se adaugă DNS-ul în Cloudflare.

Redeploy după modificări (rsync + rebuild, ~3 minute):

```bash
./deploy/deploy.sh root@162.55.47.131
```

Configurația de producție stă în `/opt/sevinde/.env.prod` pe server (vezi [`deploy/env.prod.example`](deploy/env.prod.example)).
Aplicația mobilă se conectează la server cu `--dart-define=API_BASE_URL=http://162.55.47.131`.
