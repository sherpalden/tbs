import type { Booking } from '../api/types'
import { formatUsd, tierLabel } from '../lib/format'

// Shown after a booking attempt. A declined payment (status FAILED) is a normal
// outcome from the backend, surfaced here distinctly from confirmation.
export function BookingResult({ booking, onDismiss }: { booking: Booking; onDismiss: () => void }) {
  const confirmed = booking.status === 'CONFIRMED'

  return (
    <div className={`result ${confirmed ? 'result--ok' : 'result--fail'}`} role="status">
      <div className="result__head">
        <span className="result__title">
          {confirmed ? '✓ Booking confirmed' : '✕ Payment failed'}
        </span>
        <button type="button" className="result__close" aria-label="Dismiss" onClick={onDismiss}>
          ×
        </button>
      </div>
      <p className="result__meta">
        <code>{booking.id}</code> · {formatUsd(booking.totalCents)}
      </p>
      {!confirmed && booking.failureReason && (
        <p className="result__reason">{booking.failureReason}</p>
      )}
      <ul className="result__items">
        {booking.items.map((item) => (
          <li key={item.tier}>
            {item.quantity}× {tierLabel(item.tier)}
          </li>
        ))}
      </ul>
    </div>
  )
}
