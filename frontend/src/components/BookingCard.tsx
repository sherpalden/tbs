import type { Booking, BookingStatus } from '../api/types'
import { formatDate, formatUsd, tierLabel } from '../lib/format'

const STATUS_LABEL: Record<BookingStatus, string> = {
  CONFIRMED: 'Confirmed',
  PENDING: 'Pending',
  FAILED: 'Failed',
}

export function BookingCard({ booking, eventName }: { booking: Booking; eventName: string }) {
  return (
    <div className="booking-card">
      <div className="booking-card__main">
        <div className="booking-card__head">
          <h3 className="booking-card__event">{eventName}</h3>
          <span className={`status status--${booking.status.toLowerCase()}`}>
            {STATUS_LABEL[booking.status]}
          </span>
        </div>
        <p className="booking-card__items">
          {booking.items.map((i) => `${i.quantity}× ${tierLabel(i.tier)}`).join('  ·  ')}
        </p>
        {booking.status === 'FAILED' && booking.failureReason && (
          <p className="booking-card__reason">{booking.failureReason}</p>
        )}
        <p className="booking-card__meta">
          <code>{booking.id}</code> · {formatDate(booking.createdAt)}
        </p>
      </div>
      <div className="booking-card__total">{formatUsd(booking.totalCents)}</div>
    </div>
  )
}
