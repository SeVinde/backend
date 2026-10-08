import { lazy } from 'react'
import { Route, Routes } from 'react-router-dom'
import { RequireAuth } from './auth/RequireAuth'
import { AppLayout } from './layout/AppLayout'
import { tablePath } from './lib/routes'
import { LoginPage } from './pages/LoginPage'
import type { AdminTable } from './api/admin'

const CategoriesPage = lazy(() => import('./pages/CategoriesPage').then((m) => ({ default: m.CategoriesPage })))
const ConversationsPage = lazy(() => import('./pages/ConversationsPage').then((m) => ({ default: m.ConversationsPage })))
const DashboardPage = lazy(() => import('./pages/DashboardPage').then((m) => ({ default: m.DashboardPage })))
const GenericTablePage = lazy(() => import('./pages/GenericTablePage').then((m) => ({ default: m.GenericTablePage })))
const ListingsPage = lazy(() => import('./pages/ListingsPage').then((m) => ({ default: m.ListingsPage })))
const NotFoundPage = lazy(() => import('./pages/NotFoundPage').then((m) => ({ default: m.NotFoundPage })))
const OffersPage = lazy(() => import('./pages/OffersPage').then((m) => ({ default: m.OffersPage })))
const PagesPage = lazy(() => import('./pages/PagesPage').then((m) => ({ default: m.PagesPage })))
const ReportsPage = lazy(() => import('./pages/ReportsPage').then((m) => ({ default: m.ReportsPage })))
const UsersPage = lazy(() => import('./pages/UsersPage').then((m) => ({ default: m.UsersPage })))

const GENERIC: AdminTable[] = [
  'listing_images',
  'listing_specs',
  'reviews',
  'favorites',
  'saved_searches',
  'refresh_tokens',
  'password_resets',
  'messages',
  'notifications',
  'transactions',
]

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        element={
          <RequireAuth>
            <AppLayout />
          </RequireAuth>
        }
      >
        <Route index element={<DashboardPage />} />
        <Route path={tablePath('users')} element={<UsersPage />} />
        <Route path={tablePath('listings')} element={<ListingsPage />} />
        <Route path={tablePath('categories')} element={<CategoriesPage />} />
        <Route path={tablePath('reports')} element={<ReportsPage />} />
        <Route path={tablePath('conversations')} element={<ConversationsPage />} />
        <Route path={tablePath('offers')} element={<OffersPage />} />
        <Route path={tablePath('pages')} element={<PagesPage />} />
        {GENERIC.map((t) => (
          <Route key={t} path={tablePath(t)} element={<GenericTablePage table={t} />} />
        ))}
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
  )
}
