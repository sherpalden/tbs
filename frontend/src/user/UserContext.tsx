import { createContext, useContext, useMemo, useState, type ReactNode } from 'react'

export interface MockUser {
  id: string
  name: string
}

// Preset mocked users. Switching between them lets you place bookings as two
// distinct people — the brief's "two users must not book the same ticket"
// scenario, made demonstrable. No auth/user management is involved.
//
// "Demo" (user-demo) is the identity the seed data attributes its 30 bookings
// to, and is the default so the "My bookings" view is populated out of the box.
export const MOCK_USERS: MockUser[] = [
  { id: 'user-demo', name: 'Demo' },
  { id: 'user-ava', name: 'Ava' },
  { id: 'user-ben', name: 'Ben' },
  { id: 'user-cleo', name: 'Cleo' },
]

interface UserContextValue {
  user: MockUser
  users: MockUser[]
  setUser: (user: MockUser) => void
}

const UserContext = createContext<UserContextValue | null>(null)

export function UserProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<MockUser>(MOCK_USERS[0])
  const value = useMemo(() => ({ user, users: MOCK_USERS, setUser }), [user])
  return <UserContext.Provider value={value}>{children}</UserContext.Provider>
}

export function useUser(): UserContextValue {
  const ctx = useContext(UserContext)
  if (!ctx) throw new Error('useUser must be used within a UserProvider')
  return ctx
}
