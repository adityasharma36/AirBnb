import { Search, SlidersHorizontal, X } from 'lucide-react';

interface HotelSearchBarProps {
  query: string;
  minRating: string;
  onQueryChange: (value: string) => void;
  onMinRatingChange: (value: string) => void;
  onSubmit: () => void;
  onReset: () => void;
}

export function HotelSearchBar({
  query,
  minRating,
  onQueryChange,
  onMinRatingChange,
  onSubmit,
  onReset,
}: HotelSearchBarProps) {
  const hasFilters = query.trim() !== '' || minRating !== '';

  return (
    <search aria-label="Search stays">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          onSubmit();
        }}
        className="flex flex-col md:flex-row items-stretch md:items-end gap-3 rounded-2xl border border-line bg-white p-3 shadow-sm"
      >
        <div className="flex-1 flex flex-col gap-1">
          <label htmlFor="hotel-search-q" className="text-xs font-semibold text-ink px-1">
            Destination or hotel name
          </label>
          <div className="relative">
            <Search
              className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-ink-muted"
              aria-hidden="true"
            />
            <input
              id="hotel-search-q"
              name="q"
              type="search"
              value={query}
              onChange={(e) => onQueryChange(e.target.value)}
              placeholder="Search Bhopal, Taj Lakefront, MP Nagar…"
              autoCorrect="off"
              spellCheck={false}
              enterKeyHint="search"
              className="min-h-11 w-full rounded-xl border border-line bg-surface/60 pl-9 pr-3 text-ink focus:bg-white"
            />
          </div>
        </div>

        <div className="md:w-48 flex flex-col gap-1">
          <label htmlFor="hotel-min-rating" className="text-xs font-semibold text-ink px-1 inline-flex items-center gap-1">
            <SlidersHorizontal className="h-3.5 w-3.5" aria-hidden="true" />
            Minimum rating
          </label>
          <select
            id="hotel-min-rating"
            name="minRating"
            value={minRating}
            onChange={(e) => onMinRatingChange(e.target.value)}
            className="min-h-11 w-full rounded-xl border border-line bg-surface/60 px-3 text-ink focus:bg-white"
          >
            <option value="">Any rating</option>
            <option value="4.5">4.5+ stars</option>
            <option value="4.0">4.0+ stars</option>
            <option value="3.5">3.5+ stars</option>
          </select>
        </div>

        <div className="flex items-center gap-2">
          <button
            type="submit"
            className="min-h-11 flex-1 md:flex-none inline-flex items-center justify-center gap-2 rounded-xl bg-brand px-5 text-sm font-semibold text-white hover:bg-brand-hover"
          >
            <Search className="h-4 w-4" aria-hidden="true" />
            Search
          </button>
          {hasFilters && (
            <button
              type="button"
              onClick={onReset}
              className="min-h-11 inline-flex items-center justify-center gap-1 rounded-xl border border-line px-3.5 text-sm font-medium text-ink-muted hover:bg-surface hover:text-ink"
            >
              <X className="h-4 w-4" aria-hidden="true" />
              Clear
            </button>
          )}
        </div>
      </form>
    </search>
  );
}
