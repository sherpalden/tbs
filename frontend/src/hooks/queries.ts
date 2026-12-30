import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import type { BookingFilter, BookRequest } from '../api/types'
import { useUser } from '../user/UserContext'

// Server state lives in React Query: declarative fetching, caching, and
// invalidation keep components free of manual loading/error plumbing.

export function useEvents() {
  return useQuery({ queryKey: ['events'], queryFn: api.listEvents })
}

export function useTiers(eventId: string | null) {
  return useQuery({
    queryKey: ['tiers', eventId],
    queryFn: () => api.eventTiers(eventId as string),
    enabled: eventId !== null,
  })
}

export function useMyBookings(filter: BookingFilter) {
  const { user } = useUser()
  return useQuery({
    queryKey: ['bookings', user.id, filter],
    queryFn: () => api.listBookings(user.id, filter),
  })
}

export function useBook(eventId: string) {
  const queryClient = useQueryClient()
  const { user } = useUser()

  return useMutation({
    // A fresh idempotency key per booking attempt; the backend dedupes retries.
    mutationFn: (req: BookRequest) => api.book(req, user.id, crypto.randomUUID()),
    onSuccess: () => {
      // Reflect the new availability and refresh the user's booking list.
      queryClient.invalidateQueries({ queryKey: ['tiers', eventId] })
      queryClient.invalidateQueries({ queryKey: ['bookings', user.id] })
    },
  })
}
