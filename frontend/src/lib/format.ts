import type { Tier } from '../api/types'

const usd = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' })

export function formatUsd(cents: number): string {
  return usd.format(cents / 100)
}

export function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  })
}

const TIER_LABELS: Record<Tier, string> = {
  VIP: 'VIP',
  FRONT_ROW: 'Front Row',
  GA: 'General Admission',
}

export function tierLabel(tier: Tier): string {
  return TIER_LABELS[tier]
}

// Mirrors the backend's MaxTicketsPerOrder so the UI can guide the user before
// the server rejects an oversized order.
export const MAX_PER_ORDER = 10
