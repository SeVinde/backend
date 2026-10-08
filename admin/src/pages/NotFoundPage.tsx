import { Button } from '@mantine/core'
import { Link } from 'react-router-dom'
import { EmptyState } from '../components/States'

export function NotFoundPage() {
  return (
    <EmptyState
      title="Pagina nu există"
      description="Verifică adresa sau întoarce-te la dashboard."
      action={
        <Button component={Link} to="/" size="xs">
          Mergi la dashboard
        </Button>
      }
    />
  )
}
