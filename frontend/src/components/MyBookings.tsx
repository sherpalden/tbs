import { useState } from 'react'
import type { BookingFilter } from '../api/types'
import { useEvents, useMyBookings } from '../hooks/queries'
import { useUser } from '../user/UserContext'
import { BookingCard } from './BookingCard'
import { Loading, ErrorNote, EmptyNote } from './Feedback'

export function MyBookings() {
  const { user } = useUser()
  const [filter, setFilter] = useState<BookingFilter>('active')

  const { data, isLoading, error, fetchNextPage, hasNextPage, isFetchingNextPage } =
    useMyBookings(filter)
  const bookings = data?.pages.flatMap((p) => p.items) ?? []

  const { data: events } = useEvents()
  const eventName = (id: string) =>
    events?.pages.flatMap((p) => p.items).find((e) => e.id === id)?.name ?? id

  return (
    <section>
      <div className="page-head page-head--row">
        <div>
          <h1 className="page-title">My bookings</h1>
          <p className="page-subtitle">Booking as {user.name}.</p>
        </div>
        <div className="segmented" role="tablist">
          <button
            type="button"
            className={filter === 'active' ? 'is-active' : ''}
            onClick={() => setFilter('active')}
          >
            Active
          </button>
          <button
            type="button"
            className={filter === 'all' ? 'is-active' : ''}
            onClick={() => setFilter('all')}
          >
            All
          </button>
        </div>
      </div>

      {isLoading && <Loading />}
      {error && <ErrorNote message={(error as Error).message} />}
      {!isLoading && !error && bookings.length === 0 && (
        <EmptyNote
          message={filter === 'active' ? 'No active bookings yet.' : 'No bookings yet.'}
        />
      )}
      {bookings.length > 0 && (
        <>
          <div className="booking-list">
            {bookings.map((booking) => (
              <BookingCard
                key={booking.id}
                booking={booking}
                eventName={eventName(booking.eventId)}
              />
            ))}
          </div>
          {hasNextPage && (
            <div className="load-more">
              <button
                type="button"
                className="btn btn--ghost"
                onClick={() => fetchNextPage()}
                disabled={isFetchingNextPage}
              >
                {isFetchingNextPage ? 'Loading…' : 'Load more'}
              </button>
            </div>
          )}
        </>
      )}
    </section>
  )
}
