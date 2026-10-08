import { useQueryClient } from '@tanstack/react-query'
import { useCallback } from 'react'
import { notifyError, notifySuccess } from './notify'

/**
 * Rulează o acțiune admin cu notificare de succes/eroare și invalidează cache-ul.
 * Returnează `true` dacă a reușit.
 */
export function useAdminAction() {
  const queryClient = useQueryClient()
  return useCallback(
    async (fn: () => Promise<unknown>, successMessage: string | (() => string), invalidate: readonly unknown[][] = [['admin']]) => {
      try {
        await fn()
        notifySuccess(typeof successMessage === 'function' ? successMessage() : successMessage)
        await Promise.all(invalidate.map((key) => queryClient.invalidateQueries({ queryKey: key })))
        return true
      } catch (err) {
        notifyError(err)
        return false
      }
    },
    [queryClient],
  )
}
