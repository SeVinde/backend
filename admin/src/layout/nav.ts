import {
  IconArrowsExchange,
  IconBell,
  IconCategory,
  IconCoins,
  IconFileText,
  IconFlag,
  IconHeart,
  IconKey,
  IconLayoutDashboard,
  IconListDetails,
  IconLockQuestion,
  IconMessage,
  IconMessages,
  IconPhoto,
  IconSearch,
  IconSpeakerphone,
  IconStar,
  IconUsers,
  type Icon,
} from '@tabler/icons-react'
import type { AdminTable } from '../api/admin'
import { tablePath } from '../lib/routes'
import { TABLE_LABELS } from '../lib/schema'

export interface NavItem {
  label: string
  path: string
  icon: Icon
  table?: AdminTable
}

export interface NavGroup {
  label: string | null
  items: NavItem[]
}

const t = (table: AdminTable, icon: Icon): NavItem => ({ label: TABLE_LABELS[table], path: tablePath(table), icon, table })

export const NAV_GROUPS: NavGroup[] = [
  { label: null, items: [{ label: 'Dashboard', path: '/', icon: IconLayoutDashboard }] },
  {
    label: 'Conținut',
    items: [
      t('listings', IconSpeakerphone),
      t('categories', IconCategory),
      t('listing_images', IconPhoto),
      t('listing_specs', IconListDetails),
      t('reports', IconFlag),
      t('pages', IconFileText),
    ],
  },
  {
    label: 'Utilizatori',
    items: [
      t('users', IconUsers),
      t('reviews', IconStar),
      t('favorites', IconHeart),
      t('saved_searches', IconSearch),
      t('refresh_tokens', IconKey),
      t('password_resets', IconLockQuestion),
    ],
  },
  {
    label: 'Comunicare',
    items: [
      t('conversations', IconMessages),
      t('messages', IconMessage),
      t('offers', IconArrowsExchange),
      t('notifications', IconBell),
    ],
  },
  { label: 'Financiar', items: [t('transactions', IconCoins)] },
]

export const ALL_NAV_ITEMS = NAV_GROUPS.flatMap((g) => g.items)
