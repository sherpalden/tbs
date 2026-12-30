import type {
  Booking,
  BookingFilter,
  BookRequest,
  EventSummary,
  TierAvailability,
} from './types'

// ApiError carries the HTTP status so the UI can tell a sold-out (409) apart
// from a validation error (400) if it wants to.
export class ApiError extends Error {
  constructor(
    public readonly status: number,
    message: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

const BASE = '/api'

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, init)
  const text = await res.text()
  const body = text ? JSON.parse(text) : undefined
  if (!res.ok) {
    // The backend returns { "error": "..." } on failures.
    throw new ApiError(res.status, body?.error ?? `Request failed (${res.status})`)
  }
  return body as T
}

export const api = {
  listEvents: () => request<EventSummary[]>('/events'),

  eventTiers: (eventId: string) => request<TierAvailability[]>(`/events/${eventId}/tiers`),

  getBooking: (id: string) => request<Booking>(`/bookings/${id}`),

  // The current user's bookings; the backend reads X-User-Id as the principal.
  listBookings: (userId: string, filter: BookingFilter = 'active') =>
    request<Booking[]>(`/bookings?status=${filter}`, {
      headers: { 'X-User-Id': userId },
    }),

  // userId -> X-User-Id (mocked identity); idempotencyKey -> Idempotency-Key so
  // a retried request never books or charges twice.
  book: (req: BookRequest, userId: string, idempotencyKey: string) =>
    request<Booking>('/bookings', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'X-User-Id': userId,
        'Idempotency-Key': idempotencyKey,
      },
      body: JSON.stringify(req),
    }),
}
