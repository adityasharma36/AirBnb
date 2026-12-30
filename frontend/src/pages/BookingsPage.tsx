import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { CalendarCheck, CheckCircle2, MessageSquarePlus, RefreshCw } from 'lucide-react';
import { bookingApi } from '../api/booking.api';
import { useAuth } from '../context/AuthContext';
import { useToast } from '../context/ToastContext';
import type { Booking } from '../types/booking';
import { formatCurrency, formatDate, getErrorMessage } from '../utils/format';
import { LoadingSpinner } from '../components/common/LoadingSpinner';
import { EmptyState } from '../components/common/EmptyState';
import { BookingStatusBadge } from '../components/common/StatusBadge';

export function BookingsPage() {
  const { user } = useAuth();
  const { showToast } = useToast();

  const [bookings, setBookings] = useState<Booking[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [confirmingKey, setConfirmingKey] = useState<string | null>(null);
  const [manualKey, setManualKey] = useState('');
  const [manualConfirming, setManualConfirming] = useState(false);

  const loadBookings = useCallback(async () => {
    if (!user) return;
    setLoading(true);
    setError('');
    try {
      const data = await bookingApi.getUserBookings(user.id);
      setBookings(data);
    } catch (err) {
      setError(getErrorMessage(err, 'Could not load your bookings.'));
    } finally {
      setLoading(false);
    }
  }, [user]);

  useEffect(() => {
    loadBookings();
  }, [loadBookings]);

  const handleConfirm = async (idempotencyKey: string) => {
    setConfirmingKey(idempotencyKey);
    try {
      const updated = await bookingApi.confirmBooking(idempotencyKey);
      setBookings((prev) =>
        prev.map((b) =>
          b.id === updated.id
            ? {
                ...b,
                status: updated.status,
                ideompotency: b.ideompotency ? { ...b.ideompotency, finalized: true } : b.ideompotency,
              }
            : b
        )
      );
      showToast(`Booking #${updated.id} confirmed!`, 'success');
    } catch (err) {
      showToast(getErrorMessage(err, 'Failed to confirm booking.'), 'error');
    } finally {
      setConfirmingKey(null);
    }
  };

  const handleManualConfirm = async (e: React.FormEvent) => {
    e.preventDefault();
    const key = manualKey.trim();
    if (!key) return;
    setManualConfirming(true);
    try {
      const updated = await bookingApi.confirmBooking(key);
      setManualKey('');
      showToast(`Booking #${updated.id} confirmed!`, 'success');
      await loadBookings();
    } catch (err) {
      showToast(getErrorMessage(err, 'Invalid or already finalized idempotency key.'), 'error');
    } finally {
      setManualConfirming(false);
    }
  };

  return (
    <div className="mx-auto max-w-6xl px-4 py-8 sm:px-6 lg:px-8 space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold text-ink">My Bookings</h1>
          <p className="mt-1 text-sm text-ink-muted">Track reservations, finalize pending bookings, or leave a review.</p>
        </div>
        <button
          type="button"
          onClick={loadBookings}
          className="inline-flex min-h-10 items-center gap-1.5 rounded-xl border border-line bg-white px-4 text-sm font-medium text-ink hover:bg-surface"
        >
          <RefreshCw className="h-4 w-4" aria-hidden="true" />
          Refresh
        </button>
      </div>

      {/* Confirm by Idempotency Key helper */}
      <form
        onSubmit={handleManualConfirm}
        className="flex flex-col sm:flex-row sm:items-end gap-3 rounded-2xl border border-line bg-surface/60 p-4"
      >
        <div className="flex-1 flex flex-col gap-1">
          <label htmlFor="manual-idem-key" className="text-xs font-semibold text-ink">
            Confirm a booking using its idempotency key
          </label>
          <input
            id="manual-idem-key"
            name="idempotencyKey"
            type="text"
            spellCheck={false}
            autoCapitalize="none"
            value={manualKey}
            onChange={(e) => setManualKey(e.target.value)}
            placeholder="Paste UUID idempotency key…"
            className="min-h-11 rounded-xl border border-ink-muted/50 bg-white px-3.5 text-sm text-ink"
          />
        </div>
        <button
          type="submit"
          disabled={manualConfirming || !manualKey.trim()}
          className="min-h-11 inline-flex items-center justify-center gap-2 rounded-xl bg-ink px-5 text-sm font-semibold text-white hover:bg-black disabled:opacity-50"
        >
          <CheckCircle2 className="h-4 w-4" aria-hidden="true" />
          {manualConfirming ? 'Confirming…' : 'Confirm booking'}
        </button>
      </form>

      {loading && <LoadingSpinner label="Loading your bookings…" />}

      {!loading && error && (
        <EmptyState
          icon={<CalendarCheck className="h-6 w-6 text-danger" aria-hidden="true" />}
          title="Could not load bookings"
          description={error}
          action={
            <button
              type="button"
              onClick={loadBookings}
              className="min-h-11 rounded-lg bg-brand px-5 text-sm font-semibold text-white hover:bg-brand-hover"
            >
              Try again
            </button>
          }
        />
      )}

      {!loading && !error && bookings.length === 0 && (
        <EmptyState
          icon={<CalendarCheck className="h-6 w-6" aria-hidden="true" />}
          title="No bookings yet"
          description="Explore available stays and reserve your first trip."
          action={
            <Link
              to="/"
              className="inline-flex min-h-11 items-center rounded-lg bg-brand px-5 text-sm font-semibold text-white hover:bg-brand-hover"
            >
              Explore stays
            </Link>
          }
        />
      )}

      {!loading && !error && bookings.length > 0 && (
        <div
          tabIndex={0}
          role="region"
          aria-labelledby="bookings-table-caption"
          className="table-wrapper"
        >
          <table className="responsive-table">
            <caption id="bookings-table-caption" className="visually-hidden">
              List of your hotel bookings
            </caption>
            <thead>
              <tr>
                <th scope="col">Booking</th>
                <th scope="col">Hotel</th>
                <th scope="col">Dates</th>
                <th scope="col">Amount</th>
                <th scope="col">Status</th>
                <th scope="col">Actions</th>
              </tr>
            </thead>
            <tbody>
              {bookings.map((booking) => {
                const idemKey = booking.ideompotency?.idemKey;
                const canConfirm = booking.status === 'PENDING' && Boolean(idemKey) && !booking.ideompotency?.finalized;

                return (
                  <tr key={booking.id}>
                    <th scope="row">#{booking.id}</th>
                    <td data-label="Hotel">
                      <Link to={`/hotels/${booking.hotelId}`} className="font-medium text-brand hover:underline">
                        Hotel #{booking.hotelId}
                      </Link>
                      <span className="ml-1.5 text-xs text-ink-muted">(Cat #{booking.roomCategoryId})</span>
                    </td>
                    <td data-label="Dates" className="whitespace-nowrap">
                      {formatDate(booking.checkInDate)} → {formatDate(booking.checkOutDate)}
                    </td>
                    <td data-label="Amount" className="font-semibold">
                      {formatCurrency(booking.bookingAmount)}
                    </td>
                    <td data-label="Status">
                      <BookingStatusBadge status={booking.status} />
                    </td>
                    <td data-label="Actions">
                      <div className="flex flex-wrap items-center gap-2">
                        {canConfirm && idemKey && (
                          <button
                            type="button"
                            onClick={() => handleConfirm(idemKey)}
                            disabled={confirmingKey === idemKey}
                            className="inline-flex min-h-9 items-center gap-1 rounded-lg bg-ink px-3 text-xs font-semibold text-white hover:bg-black disabled:opacity-60"
                          >
                            {confirmingKey === idemKey ? 'Confirming…' : 'Confirm'}
                          </button>
                        )}
                        <Link
                          to={`/hotels/${booking.hotelId}?reviewBooking=${booking.id}`}
                          className="inline-flex min-h-9 items-center gap-1 rounded-lg border border-line px-3 text-xs font-medium text-ink hover:bg-surface"
                        >
                          <MessageSquarePlus className="h-3.5 w-3.5" aria-hidden="true" />
                          Review
                        </Link>
                      </div>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
