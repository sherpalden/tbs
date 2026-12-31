// Types mirror the backend JSON contract (internal/httpapi DTOs).

export type Tier = 'VIP' | 'FRONT_ROW' | 'GA'

export type BookingStatus = 'PENDING' | 'CONFIRMED' | 'FAILED'

export interface EventSummary {
  id: string
  name: string
  venue: string
  startsAt: string
  salesDeadline: string
}

export interface TierAvailability {
  tier: Tier
  priceCents: number
  capacity: number
  available: number
  sold: number
}

export interface BookingItem {
  tier: Tier
  quantity: number
}

export interface Booking {
  id: string
  eventId: string
  userId: string
  status: BookingStatus
  totalCents: number
  paymentRef?: string
  failureReason?: string
  createdAt: string
  items: BookingItem[]
}

// UI-level filter for the "my bookings" view. "active" is the default (anything
// not failed); "all" includes failed attempts.
export type BookingFilter = 'active' | 'all'

// Page is the cursor-paginated list envelope. nextCursor is absent on the last
// page.
export interface Page<T> {
  items: T[]
  nextCursor?: string
}

export interface BookRequest {
  eventId: string
  items: BookingItem[]
}
