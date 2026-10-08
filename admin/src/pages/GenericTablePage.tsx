import type { AdminTable } from '../api/admin'
import { TableManager } from '../components/TableManager'

const DESCRIPTIONS: Partial<Record<AdminTable, string>> = {
  listing_images: 'Imaginile încărcate pentru anunțuri (prima, după ordine, este coperta).',
  listing_specs: 'Specificațiile cheie/valoare ale anunțurilor.',
  favorites: 'Anunțurile salvate de utilizatori.',
  saved_searches: 'Căutările salvate și alertele utilizatorilor.',
  refresh_tokens: 'Sesiunile active. Revocă un token pentru a forța reautentificarea.',
  password_resets: 'Cererile de resetare a parolei (tokenurile sunt afișate doar ca prefix).',
  messages: 'Toate mesajele din conversații.',
  notifications: 'Notificările in-app trimise utilizatorilor.',
  transactions: 'Vânzările finalizate (create când un anunț devine „vândut”).',
  reviews: 'Recenziile lăsate vânzătorilor.',
}

const COLUMNS: Partial<Record<AdminTable, string[]>> = {
  listing_images: ['id', 'url', 'listing_id', 'sort_order', 'width', 'height', 'created_at'],
  messages: ['id', 'conversation_id', 'sender_id', 'type', 'text', 'offer_id', 'read_at', 'created_at'],
  refresh_tokens: ['id', 'user_id', 'user_agent', 'revoked', 'expires_at', 'created_at'],
  password_resets: ['id', 'user_id', 'token_hash', 'expires_at', 'used_at', 'created_at'],
  notifications: ['id', 'user_id', 'type', 'title', 'body', 'read_at', 'created_at'],
  reviews: ['id', 'seller_id', 'reviewer_id', 'listing_id', 'rating', 'comment', 'created_at'],
}

export function GenericTablePage({ table }: { table: AdminTable }) {
  return <TableManager key={table} table={table} description={DESCRIPTIONS[table]} columns={COLUMNS[table]} />
}
