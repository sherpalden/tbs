import { UserSwitcher } from './UserSwitcher'

export function AppHeader({
  activeTab,
  onBrowse,
  onMyBookings,
}: {
  activeTab: 'browse' | 'bookings'
  onBrowse: () => void
  onMyBookings: () => void
}) {
  return (
    <header className="header">
      <div className="container header__inner">
        <button type="button" className="brand" onClick={onBrowse}>
          <span className="brand__mark" aria-hidden>
            🎟
          </span>
          <span className="brand__name">TicketBooth</span>
        </button>

        <nav className="nav">
          <button
            type="button"
            className={`nav__link${activeTab === 'browse' ? ' nav__link--active' : ''}`}
            onClick={onBrowse}
          >
            Events
          </button>
          <button
            type="button"
            className={`nav__link${activeTab === 'bookings' ? ' nav__link--active' : ''}`}
            onClick={onMyBookings}
          >
            My bookings
          </button>
        </nav>

        <UserSwitcher />
      </div>
    </header>
  )
}
