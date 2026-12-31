import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { api } from '../api/client'
import type { BookingFilter, BookRequest } from '../api/types'
import { useUser } from '../user/UserContext'

// Server state lives in React Query: declarative fetching, caching, and
// invalidation keep components free of manual loading/error plumbing. The list
// endpoints are cursor-paginated, so they use useInfiniteQuery.

export function useEvents() {
  return useInfiniteQuery({
    queryKey: ['events'],
    queryFn: ({ pageParam }) => api.listEvents(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) => lastPage.nextCursor,
  })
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
  return useInfiniteQuery({
    queryKey: ['bookings', user.id, filter],
    queryFn: ({ pageParam }) => api.listBookings(user.id, filter, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) => lastPage.nextCursor,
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
