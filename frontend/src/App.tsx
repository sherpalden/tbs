import { useState } from 'react'
import { AppHeader } from './components/AppHeader'
import { EventList } from './components/EventList'
import { EventDetail } from './components/EventDetail'
import { MyBookings } from './components/MyBookings'

// One navigation state models the three views: the event list, an event's
// booking detail, and the current user's bookings. No router needed.
type View = { name: 'browse' } | { name: 'event'; id: string } | { name: 'bookings' }

export function App() {
  const [view, setView] = useState<View>({ name: 'browse' })
  const activeTab = view.name === 'bookings' ? 'bookings' : 'browse'

  return (
    <div className="app">
      <AppHeader
        activeTab={activeTab}
        onBrowse={() => setView({ name: 'browse' })}
        onMyBookings={() => setView({ name: 'bookings' })}
      />
      <main className="container main">
        {view.name === 'browse' && (
          <EventList onSelect={(id) => setView({ name: 'event', id })} />
        )}
        {view.name === 'event' && (
          <EventDetail eventId={view.id} onBack={() => setView({ name: 'browse' })} />
        )}
        {view.name === 'bookings' && <MyBookings />}
      </main>
    </div>
  )
}
