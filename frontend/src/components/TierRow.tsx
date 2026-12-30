import type { TierAvailability } from '../api/types'
import { formatUsd, tierLabel } from '../lib/format'
import { QuantityStepper } from './QuantityStepper'

export function TierRow({
  tier,
  quantity,
  onQuantityChange,
  disabled,
  canIncrement,
}: {
  tier: TierAvailability
  quantity: number
  onQuantityChange: (quantity: number) => void
  disabled: boolean
  canIncrement: boolean
}) {
  const soldOut = tier.available === 0
  const soldPct = tier.capacity > 0 ? Math.round((tier.sold / tier.capacity) * 100) : 0

  return (
    <div className={`tier-row${soldOut ? ' tier-row--soldout' : ''}`}>
      <div className="tier-row__info">
        <div className="tier-row__head">
          <span className="tier-row__name">{tierLabel(tier.tier)}</span>
          <span className="tier-row__price">{formatUsd(tier.priceCents)}</span>
        </div>
        <div className="avail">
          <div className="avail__track">
            <div className="avail__fill" style={{ width: `${soldPct}%` }} />
          </div>
          <span className="avail__text">
            {soldOut ? 'Sold out' : `${tier.available} of ${tier.capacity} left`}
          </span>
        </div>
      </div>

      <div className="tier-row__action">
        {soldOut ? (
          <span className="badge badge--soldout">Sold out</span>
        ) : (
          <QuantityStepper
            value={quantity}
            max={tier.available}
            onChange={onQuantityChange}
            disabled={disabled}
            canIncrement={canIncrement}
          />
        )}
      </div>
    </div>
  )
}
