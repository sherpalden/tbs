import { useUser } from '../user/UserContext'

// Lets you place bookings as different mocked users, so the "two users racing
// for the same ticket" story is demonstrable in the UI.
export function UserSwitcher() {
  const { user, users, setUser } = useUser()

  return (
    <label className="user-switcher">
      <span className="user-switcher__label">Booking as</span>
      <div className="user-switcher__control">
        <span className="avatar" aria-hidden>
          {user.name[0]}
        </span>
        <select
          className="user-switcher__select"
          value={user.id}
          onChange={(e) => {
            const next = users.find((u) => u.id === e.target.value)
            if (next) setUser(next)
          }}
        >
          {users.map((u) => (
            <option key={u.id} value={u.id}>
              {u.name}
            </option>
          ))}
        </select>
      </div>
    </label>
  )
}
