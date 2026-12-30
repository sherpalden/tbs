import type { EventSummary } from '../api/types'
import { formatDate } from '../lib/format'

export function EventCard({
  event,
  onSelect,
}: {
  event: EventSummary
  onSelect: () => void
}) {
  return (
    <button className="event-card" onClick={onSelect}>
      <div className="event-card__body">
        <h2 className="event-card__name">{event.name}</h2>
        <p className="event-card__venue">{event.venue}</p>
      </div>
      <div className="event-card__footer">
        <span className="event-card__date">{formatDate(event.startsAt)}</span>
        <span className="event-card__cta">Book →</span>
      </div>
    </button>
  )
}
