import { useMemo, useState } from 'react'
import type { BookingItem, Tier } from '../api/types'
import { useBook, useEvents, useTiers } from '../hooks/queries'
import { formatDate, formatUsd, MAX_PER_ORDER } from '../lib/format'
import { TierRow } from './TierRow'
import { BookingResult } from './BookingResult'
import { Loading, ErrorNote } from './Feedback'

export function EventDetail({ eventId, onBack }: { eventId: string; onBack: () => void }) {
  // The event summary is already cached from the list view — reuse it.
  const { data: events } = useEvents()
  const event = events?.pages.flatMap((p) => p.items).find((e) => e.id === eventId)

  const { data: tiers, isLoading, error } = useTiers(eventId)
  const book = useBook(eventId)

  const [quantities, setQuantities] = useState<Record<string, number>>({})

  const totalQty = useMemo(
    () => Object.values(quantities).reduce((sum, n) => sum + n, 0),
    [quantities],
  )
  const totalCents = useMemo(
    () => (tiers ?? []).reduce((sum, t) => sum + (quantities[t.tier] ?? 0) * t.priceCents, 0),
    [tiers, quantities],
  )

  const salesClosed = event ? new Date(event.salesDeadline).getTime() <= Date.now() : false
  const atOrderCap = totalQty >= MAX_PER_ORDER
  const disabled = salesClosed || book.isPending

  function setQty(tier: Tier, qty: number) {
    setQuantities((prev) => ({ ...prev, [tier]: qty }))
  }

  function handleBook() {
    if (!tiers) return
    const items: BookingItem[] = tiers
      .filter((t) => (quantities[t.tier] ?? 0) > 0)
      .map((t) => ({ tier: t.tier, quantity: quantities[t.tier] }))
    if (items.length === 0) return
    // Clear the cart on success; the result banner shows what was booked.
    book.mutate({ eventId, items }, { onSuccess: () => setQuantities({}) })
  }

  return (
    <section>
      <button type="button" className="back" onClick={onBack}>
        ← All events
      </button>

      {event && (
        <div className="detail-head">
          <h1 className="page-title">{event.name}</h1>
          <p className="page-subtitle">
            {event.venue} · {formatDate(event.startsAt)}
          </p>
          <span className={`deadline${salesClosed ? ' deadline--closed' : ''}`}>
            {salesClosed ? 'Sales closed' : `Sales close ${formatDate(event.salesDeadline)}`}
          </span>
        </div>
      )}

      {isLoading && <Loading />}
      {error && <ErrorNote message={(error as Error).message} />}

      {tiers && (
        <div className="booking">
          <div className="tier-list">
            {tiers.map((t) => (
              <TierRow
                key={t.tier}
                tier={t}
                quantity={quantities[t.tier] ?? 0}
                onQuantityChange={(q) => setQty(t.tier, q)}
                disabled={disabled}
                canIncrement={!atOrderCap}
              />
            ))}
          </div>

          <aside className="summary">
            <div className="summary__row">
              <span>Tickets</span>
              <span>{totalQty}</span>
            </div>
            <div className="summary__row summary__row--total">
              <span>Total</span>
              <span>{formatUsd(totalCents)}</span>
            </div>
            {atOrderCap && (
              <p className="summary__hint">Max {MAX_PER_ORDER} tickets per order.</p>
            )}

            <button
              type="button"
              className="btn btn--primary"
              onClick={handleBook}
              disabled={disabled || totalQty === 0}
            >
              {book.isPending ? 'Booking…' : salesClosed ? 'Sales closed' : 'Book now'}
            </button>

            {book.error && <ErrorNote message={(book.error as Error).message} />}
          </aside>
        </div>
      )}

      {book.data && <BookingResult booking={book.data} onDismiss={() => book.reset()} />}
    </section>
  )
}
