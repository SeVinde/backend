import { notifications } from '@mantine/notifications'
import { toApiError } from '../api/client'

export function notifySuccess(message: string, title?: string) {
  notifications.show({ color: 'green', title, message, autoClose: 3500 })
}

export function notifyError(err: unknown, title = 'Eroare') {
  const e = toApiError(err)
  notifications.show({ color: 'red', title, message: e.message, autoClose: 6000 })
}
