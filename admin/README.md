# SeVinde – panou de administrare

React 18 + TypeScript + Vite + Mantine 7. Contractul API este în `../docs/SPEC.md` (§3.2, §6).

## Comenzi

```bash
npm install
npm run dev        # http://localhost:5173/admin/ – proxy /api și /uploads → http://localhost:8080
npm run build      # tsc + build în dist/ (servit de backend la /admin când ADMIN_DIR=admin/dist)
npm run lint       # ESLint (0 avertismente permise)
npm test           # Vitest + Testing Library
```

Ținta proxy-ului din dev se poate schimba: `API_PROXY_TARGET=http://localhost:9000 npm run dev`.

## Cont admin demo

`admin@sevinde.ro` / `Admin123!` (creat de seed-ul backend: `make seed` sau `SEED_ON_START=true`). Conturile fără `role: "admin"` sunt refuzate la login.

## Structură

- `src/api/` – `client.ts` (axios, Bearer, refresh automat la 401, mapare erori), `admin.ts` (funcții tipizate pentru rutele admin), `types.ts`
- `src/components/TableManager.tsx` – manager generic de tabelă construit din `GET /admin/schema` (paginare/sortare/căutare server-side, filtre, CRUD, soft/hard delete); starea e în URL (`?q=&status=&page=&view=ID`)
- `src/pages/` – Dashboard, Utilizatori, Anunțuri, Categorii (arbore), Rapoarte, Conversații, Oferte + pagini generice
- `src/lib/schema.ts` – helpers peste `GET /admin/schema` (sursa unică de adevăr: coloane, tipuri, `label`, `enum`, `min/max`, `relation.display_key`, `write_only`, `soft_delete`, `actions`), plus etichete/culori în română ca fallback de afișare. Nu există schemă locală de rezervă: dacă `/admin/schema` eșuează, tabelele afișează eroarea cu „Reîncearcă”
