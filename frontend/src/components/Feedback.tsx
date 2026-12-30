// Small shared presentational helpers for loading / error / empty states.

export function Loading({ label = 'Loading…' }: { label?: string }) {
  return <div className="note note--muted">{label}</div>
}

export function ErrorNote({ message }: { message: string }) {
  return <div className="note note--error">{message}</div>
}

export function EmptyNote({ message }: { message: string }) {
  return <div className="note note--muted">{message}</div>
}
