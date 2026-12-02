// Left sidebar of the store: platform, region, type and price range.
// It doesn't keep the filters itself: it reads them from the URL params it gets
// and reports changes with onChange, and StorePage writes them to the URL.
// The choices (platforms, regions, types) come from GET /api/filters, so a new
// platform in the database appears here without changing the frontend.
import { useState, type FormEvent } from 'react'
import { fetchFilters } from '../../api/client.ts'
import { useApi } from '../../api/useApi.ts'
import { typeLabel } from '../../utils/format.ts'
import styles from './StorePage.module.css'

interface Props {
  params: URLSearchParams
  onChange: (changes: Record<string, string | null>) => void
  onClear: () => void
}

// URL keeps cents ("1000"), the inputs show euros ("10").
const centsToEuros = (cents: string | null) => (cents ? String(Number(cents) / 100) : '')
const eurosToCents = (euros: string) => (euros.trim() === '' ? null : String(Math.round(Number(euros) * 100)))

export default function Filters({ params, onChange, onClear }: Props) {
  const minFromUrl = centsToEuros(params.get('min_price'))
  const maxFromUrl = centsToEuros(params.get('max_price'))

  // Phones only: the filter panel is collapsed behind a button (CSS hides the
  // button and always shows the panel on wider screens).
  const [open, setOpen] = useState(false)

  // Own loading/error state: if /api/filters fails, the product list and the
  // price filter still work, only these three groups show an error.
  const options = useApi(fetchFilters)

  const hasFilters = ['search', 'platform', 'region', 'type', 'min_price', 'max_price', 'sort'].some((k) =>
    params.has(k),
  )

  return (
    <aside className={`${styles.filters} ${open ? styles.filtersOpen : ''}`}>
      <div className={styles.filtersHeader}>
        <h2>Filters</h2>
        {hasFilters && (
          <button className={styles.clear} onClick={onClear}>
            Clear all
          </button>
        )}
        <button className={styles.toggle} onClick={() => setOpen(!open)} aria-expanded={open}>
          {open ? 'Hide' : 'Show'}
        </button>
      </div>

      {options.loading && (
        <div className={styles.group} aria-busy="true" aria-label="Loading filters">
          {[1, 2, 3, 4, 5].map((i) => (
            <div key={i} className={`${styles.optionSkeleton} skeleton`} />
          ))}
        </div>
      )}

      {options.error && (
        <div className={styles.group} role="alert">
          <span className={styles.optionsError}>Couldn't load filters.</span>
          <button className="btn-secondary" onClick={options.retry}>
            Try again
          </button>
        </div>
      )}

      {options.data && (
        <>
          <FilterGroup title="Platform" name="platform" options={options.data.platforms} params={params} onChange={onChange} />
          <FilterGroup title="Region" name="region" options={options.data.regions} params={params} onChange={onChange} />
          <FilterGroup
            title="Type"
            name="type"
            options={options.data.types}
            labels={typeLabel}
            params={params}
            onChange={onChange}
          />
        </>
      )}

      {/* key: a fresh form when the URL prices change (e.g. "Clear all"). */}
      <PriceFilter key={`${minFromUrl}-${maxFromUrl}`} initialMin={minFromUrl} initialMax={maxFromUrl} onChange={onChange} />
    </aside>
  )
}

// The price inputs have local state: the URL is only updated on "Apply",
// not on every keystroke (which would send a request per key).
function PriceFilter({
  initialMin,
  initialMax,
  onChange,
}: {
  initialMin: string
  initialMax: string
  onChange: Props['onChange']
}) {
  const [min, setMin] = useState(initialMin)
  const [max, setMax] = useState(initialMax)

  function apply(e: FormEvent) {
    e.preventDefault()
    onChange({ min_price: eurosToCents(min), max_price: eurosToCents(max) })
  }

  return (
    <form className={styles.group} onSubmit={apply}>
      <h3>Price (€)</h3>
      <div className={styles.priceInputs}>
        <input
          type="number"
          min="0"
          step="0.01"
          placeholder="Min"
          value={min}
          onChange={(e) => setMin(e.target.value)}
          aria-label="Minimum price in euros"
        />
        <span>–</span>
        <input
          type="number"
          min="0"
          step="0.01"
          placeholder="Max"
          value={max}
          onChange={(e) => setMax(e.target.value)}
          aria-label="Maximum price in euros"
        />
      </div>
      <button type="submit" className="btn-primary">
        Apply
      </button>
    </form>
  )
}

interface GroupProps {
  title: string
  name: string // URL / API param name
  options: string[]
  labels?: (value: string) => string
  params: URLSearchParams
  onChange: Props['onChange']
}

// One group of radio buttons: "All" + one per option. The API takes one value per filter.
function FilterGroup({ title, name, options, labels = (v) => v, params, onChange }: GroupProps) {
  const current = params.get(name) ?? ''
  return (
    <fieldset className={styles.group}>
      <legend>{title}</legend>
      {['', ...options].map((value) => (
        <label key={value || 'all'} className={styles.option}>
          <input
            type="radio"
            name={name}
            value={value}
            checked={current === value}
            onChange={() => onChange({ [name]: value || null })}
          />
          {value ? labels(value) : 'All'}
        </label>
      ))}
    </fieldset>
  )
}
