export function QuantityStepper({
  value,
  max,
  onChange,
  disabled = false,
  canIncrement = true,
}: {
  value: number
  max: number
  onChange: (value: number) => void
  disabled?: boolean
  canIncrement?: boolean
}) {
  return (
    <div className="stepper">
      <button
        type="button"
        className="stepper__btn"
        aria-label="Decrease quantity"
        onClick={() => onChange(Math.max(0, value - 1))}
        disabled={disabled || value <= 0}
      >
        −
      </button>
      <span className="stepper__value">{value}</span>
      <button
        type="button"
        className="stepper__btn"
        aria-label="Increase quantity"
        onClick={() => onChange(Math.min(max, value + 1))}
        disabled={disabled || !canIncrement || value >= max}
      >
        +
      </button>
    </div>
  )
}
