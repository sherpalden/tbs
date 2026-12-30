import { useEvents } from '../hooks/queries'
import { EventCard } from './EventCard'
import { Loading, ErrorNote, EmptyNote } from './Feedback'

export function EventList({ onSelect }: { onSelect: (eventId: string) => void }) {
  const { data: events, isLoading, error } = useEvents()

  return (
    <section>
      <div className="page-head">
        <h1 className="page-title">Upcoming events</h1>
        <p className="page-subtitle">Pick an event to view tiers and book tickets.</p>
      </div>

      {isLoading && <Loading />}
      {error && <ErrorNote message={(error as Error).message} />}
      {events && events.length === 0 && <EmptyNote message="No events available." />}

      {events && events.length > 0 && (
        <div className="event-grid">
          {events.map((event) => (
            <EventCard key={event.id} event={event} onSelect={() => onSelect(event.id)} />
          ))}
        </div>
      )}
    </section>
  )
}
