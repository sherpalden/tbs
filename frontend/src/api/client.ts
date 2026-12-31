import type {
  Booking,
  BookingFilter,
  BookRequest,
  EventSummary,
  Page,
  TierAvailability,
} from './types'

// query builds a querystring, dropping empty/undefined params.
function query(params: Record<string, string | number | undefined>): string {
  const u = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== '') u.set(k, String(v))
  }
  const s = u.toString()
  return s ? `?${s}` : ''
}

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
  listEvents: (cursor?: string, limit = 20) =>
    request<Page<EventSummary>>(`/events${query({ cursor, limit })}`),

  eventTiers: (eventId: string) => request<TierAvailability[]>(`/events/${eventId}/tiers`),

  getBooking: (id: string) => request<Booking>(`/bookings/${id}`),

  // The current user's bookings; the backend reads X-User-Id as the principal.
  listBookings: (userId: string, filter: BookingFilter = 'active', cursor?: string, limit = 20) =>
    request<Page<Booking>>(`/bookings${query({ status: filter, cursor, limit })}`, {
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
