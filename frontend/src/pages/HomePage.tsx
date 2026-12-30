import { useEffect, useMemo, useState } from 'react';
import { Building2, RefreshCw } from 'lucide-react';
import { hotelApi } from '../api/hotel.api';
import type { Hotel } from '../types/hotel';
import { getErrorMessage } from '../utils/format';
import { HotelCard } from '../components/hotels/HotelCard';
import { HotelSearchBar } from '../components/hotels/HotelSearchBar';
import { LoadingSpinner } from '../components/common/LoadingSpinner';
import { EmptyState } from '../components/common/EmptyState';

export function HomePage() {
  const [hotels, setHotels] = useState<Hotel[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const [queryInput, setQueryInput] = useState('');
  const [ratingInput, setRatingInput] = useState('');
  const [appliedQuery, setAppliedQuery] = useState('');
  const [appliedRating, setAppliedRating] = useState('');

  const loadHotels = async () => {
    setLoading(true);
    setError('');
    try {
      const data = await hotelApi.getAllHotels();
      setHotels(data);
    } catch (err) {
      setError(getErrorMessage(err, 'Could not load hotels. Make sure ProxyService and HotelService are running.'));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadHotels();
  }, []);

  const filteredHotels = useMemo(() => {
    const q = appliedQuery.trim().toLowerCase();
    const min = appliedRating ? Number(appliedRating) : 0;

    return hotels.filter((hotel) => {
      const matchesText =
        !q ||
        hotel.name.toLowerCase().includes(q) ||
        hotel.location.toLowerCase().includes(q) ||
        hotel.address.toLowerCase().includes(q);
      const matchesRating = !min || (hotel.rating !== null && Number(hotel.rating) >= min);
      return matchesText && matchesRating;
    });
  }, [hotels, appliedQuery, appliedRating]);

  const handleApply = () => {
    setAppliedQuery(queryInput);
    setAppliedRating(ratingInput);
  };

  const handleReset = () => {
    setQueryInput('');
    setRatingInput('');
    setAppliedQuery('');
    setAppliedRating('');
  };

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
      <section className="space-y-5">
        <div>
          <h1 className="text-3xl sm:text-4xl font-bold tracking-tight text-ink">
            Find your next stay
          </h1>
          <p className="mt-2 max-w-2xl text-base text-ink-muted">
            Browse curated hotels, check real-time room availability, reserve with idempotent bookings, and read verified guest reviews.
          </p>
        </div>

        <HotelSearchBar
          query={queryInput}
          minRating={ratingInput}
          onQueryChange={setQueryInput}
          onMinRatingChange={setRatingInput}
          onSubmit={handleApply}
          onReset={handleReset}
        />
      </section>

      <section className="mt-8" aria-labelledby="stays-heading">
        <div className="mb-5 flex items-center justify-between gap-4">
          <h2 id="stays-heading" className="text-lg font-semibold text-ink">
            {loading ? 'Loading stays…' : `${filteredHotels.length} ${filteredHotels.length === 1 ? 'stay' : 'stays'} available`}
          </h2>
          {!loading && (
            <button
              type="button"
              onClick={loadHotels}
              className="inline-flex min-h-9 items-center gap-1.5 rounded-lg border border-line px-3 text-xs font-medium text-ink-muted hover:bg-surface hover:text-ink"
            >
              <RefreshCw className="h-3.5 w-3.5" aria-hidden="true" />
              Refresh
            </button>
          )}
        </div>

        {loading && <LoadingSpinner label="Fetching hotels from Hotel Service…" />}

        {!loading && error && (
          <EmptyState
            icon={<Building2 className="h-6 w-6 text-danger" aria-hidden="true" />}
            title="Unable to load hotels"
            description={error}
            action={
              <button
                type="button"
                onClick={loadHotels}
                className="min-h-11 rounded-lg bg-brand px-5 text-sm font-semibold text-white hover:bg-brand-hover"
              >
                Try again
              </button>
            }
          />
        )}

        {!loading && !error && filteredHotels.length === 0 && (
          <EmptyState
            icon={<Building2 className="h-6 w-6" aria-hidden="true" />}
            title="No matching stays found"
            description={
              hotels.length === 0
                ? 'No hotels have been added yet. Sign in as an admin to add the first property.'
                : 'Try clearing your search or choosing a lower minimum rating.'
            }
            action={
              hotels.length > 0 ? (
                <button
                  type="button"
                  onClick={handleReset}
                  className="min-h-11 rounded-lg border border-line bg-white px-5 text-sm font-medium text-ink hover:bg-surface"
                >
                  Clear filters
                </button>
              ) : undefined
            }
          />
        )}

        {!loading && !error && filteredHotels.length > 0 && (
          <ul className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-x-6 gap-y-8">
            {filteredHotels.map((hotel) => (
              <li key={hotel.id}>
                <HotelCard hotel={hotel} />
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
