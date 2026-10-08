import DOMPurify from 'dompurify'
import { marked } from 'marked'

/** Markdown → HTML sanitizat (GFM: tabele, liste, linkuri). Linkurile se deschid într-un tab nou. */
export function renderMarkdown(source: string): string {
  const html = marked.parse(source ?? '', { async: false, gfm: true, breaks: false })
  const clean = DOMPurify.sanitize(html, { USE_PROFILES: { html: true } })
  // Adăugăm target/rel după sanitizare (DOMPurify elimină implicit `target`).
  return clean.replace(/<a /g, '<a target="_blank" rel="noopener noreferrer" ')
}
