# SeVinde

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
