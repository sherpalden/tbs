import { useEvents } from '../hooks/queries'
import { EventCard } from './EventCard'
import { Loading, ErrorNote, EmptyNote } from './Feedback'

export function EventList({ onSelect }: { onSelect: (eventId: string) => void }) {
  const { data, isLoading, error, fetchNextPage, hasNextPage, isFetchingNextPage } =
    useEvents()
  const events = data?.pages.flatMap((p) => p.items) ?? []

  return (
    <section>
      <div className="page-head">
        <h1 className="page-title">Upcoming events</h1>
        <p className="page-subtitle">Pick an event to view tiers and book tickets.</p>
      </div>

      {isLoading && <Loading />}
      {error && <ErrorNote message={(error as Error).message} />}
      {!isLoading && !error && events.length === 0 && <EmptyNote message="No events available." />}

      {events.length > 0 && (
        <>
          <div className="event-grid">
            {events.map((event) => (
              <EventCard key={event.id} event={event} onSelect={() => onSelect(event.id)} />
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
