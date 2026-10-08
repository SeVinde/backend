import { Alert, Box, Button, Center, Paper, PasswordInput, Stack, Text, TextInput, Title } from '@mantine/core'
import { useForm } from '@mantine/form'
import { IconAlertCircle, IconLock } from '@tabler/icons-react'
import { useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'
import { toApiError } from '../api/client'
import { useAuth } from '../auth/context'
import { Logo } from '../components/Logo'
import { ThemeToggle } from '../layout/AppLayout'

export function LoginPage() {
  const { login, status } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const from = (location.state as { from?: string } | null)?.from ?? '/'

  const form = useForm({
    initialValues: { email: '', password: '' },
    validate: {
      email: (v) => (/^\S+@\S+\.\S+$/.test(v.trim()) ? null : 'Introdu un email valid'),
      password: (v) => (v.length > 0 ? null : 'Introdu parola'),
    },
  })

  if (status === 'authenticated') return <Navigate to={from} replace />

  const onSubmit = form.onSubmit(async ({ email, password }) => {
    setError(null)
    setLoading(true)
    try {
      await login(email, password)
      navigate(from, { replace: true })
    } catch (err) {
      const e = toApiError(err)
      setError(e.status === 401 ? 'Email sau parolă incorecte.' : e.message)
    } finally {
      setLoading(false)
    }
  })

  return (
    <Box mih="100vh" style={{ background: 'var(--sv-bg)' }}>
      <Box pos="absolute" top={16} right={16}>
        <ThemeToggle />
      </Box>
      <Center mih="100vh" p="md">
        <Paper w="100%" maw={420} p={32} radius={18} withBorder shadow="xs">
          <form onSubmit={onSubmit} noValidate>
            <Stack gap="lg">
              <Stack gap={6} align="center" ta="center">
                <Logo size={44} />
                <Title order={2} fz={26} mt="sm" style={{ letterSpacing: -0.8 }}>
                  Panou de administrare
                </Title>
                <Text c="dimmed" size="sm">
                  Autentifică-te cu un cont de administrator.
                </Text>
              </Stack>
              {error && (
                <Alert color="red" variant="light" icon={<IconAlertCircle size={18} />} role="alert">
                  {error}
                </Alert>
              )}
              <TextInput label="Email" placeholder="admin@sevinde.ro" autoComplete="username" size="md" {...form.getInputProps('email')} />
              <PasswordInput label="Parolă" placeholder="••••••••" autoComplete="current-password" size="md" {...form.getInputProps('password')} />
              <Button type="submit" size="md" h={50} radius={25} loading={loading} leftSection={<IconLock size={18} />}>
                Autentificare
              </Button>
            </Stack>
          </form>
        </Paper>
      </Center>
    </Box>
  )
}
