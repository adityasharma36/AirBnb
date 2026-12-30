import { useCallback, useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { ArrowLeft, BedDouble, Calendar, CheckCircle2, MapPin, Users } from 'lucide-react';
import { hotelApi } from '../api/hotel.api';
import { bookingApi } from '../api/booking.api';
import { reviewApi } from '../api/review.api';
import type { Hotel, Room, RoomCategory } from '../types/hotel';
import type { Review } from '../types/review';
import type { CreateBookingResponse } from '../types/booking';
import { useAuth } from '../context/AuthContext';
import { useToast } from '../context/ToastContext';
import { calculateNights, formatCurrency, getErrorMessage, toISODateStart, toInputDate } from '../utils/format';
import { getHotelPalette } from '../utils/hotelArtwork';
import { LoadingSpinner } from '../components/common/LoadingSpinner';
import { EmptyState } from '../components/common/EmptyState';
import { StarRatingDisplay } from '../components/common/StarRating';
import { ReviewCard } from '../components/reviews/ReviewCard';
import { ReviewForm } from '../components/reviews/ReviewForm';
import { ConfirmDialog } from '../components/common/ConfirmDialog';

export function HotelDetailPage() {
  const { id } = useParams();
  const hotelId = Number(id);
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const { user, isAuthenticated, isAdmin } = useAuth();
  const { showToast } = useToast();

  const [hotel, setHotel] = useState<Hotel | null>(null);
  const [categories, setCategories] = useState<RoomCategory[]>([]);
  const [reviews, setReviews] = useState<Review[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Booking & availability state
  const [selectedCategoryId, setSelectedCategoryId] = useState<string>('');
  const [checkInDate, setCheckInDate] = useState(toInputDate(1));
  const [checkOutDate, setCheckOutDate] = useState(toInputDate(3));
  const [totalGuest, setTotalGuest] = useState('1');
  const [checkingAvail, setCheckingAvail] = useState(false);
  const [availableRooms, setAvailableRooms] = useState<Room[] | null>(null);
  const [bookingBusy, setBookingBusy] = useState(false);
  const [pendingBooking, setPendingBooking] = useState<CreateBookingResponse | null>(null);
  const [confirmingBooking, setConfirmingBooking] = useState(false);
  const [bookingConfirmed, setBookingConfirmed] = useState(false);
  const [bookingError, setBookingError] = useState('');

  // Reviews state
  const [reviewBusy, setReviewBusy] = useState(false);
  const [editingReview, setEditingReview] = useState<Review | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Review | null>(null);
  const [deletingReview, setDeletingReview] = useState(false);

  const loadData = useCallback(async () => {
    if (!Number.isInteger(hotelId) || hotelId <= 0) {
      setError('Invalid hotel ID.');
      setLoading(false);
      return;
    }

    setLoading(true);
    setError('');
    try {
      const [hotelData, categoryData, reviewData] = await Promise.all([
        hotelApi.getHotelById(hotelId),
        hotelApi.getRoomCategories(hotelId).catch(() => [] as RoomCategory[]),
        reviewApi.getReviewsByHotel(hotelId).catch(() => [] as Review[]),
      ]);
      setHotel(hotelData);
      setCategories(categoryData);
      setReviews(reviewData);
      if (categoryData.length > 0) {
        setSelectedCategoryId((prev) => prev || String(categoryData[0].id));
      }
    } catch (err) {
      setError(getErrorMessage(err, 'Could not load hotel details.'));
    } finally {
      setLoading(false);
    }
  }, [hotelId]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const selectedCategory = useMemo(
    () => categories.find((c) => String(c.id) === selectedCategoryId) ?? null,
    [categories, selectedCategoryId]
  );

  const nights = calculateNights(checkInDate, checkOutDate);
  const estimatedPrice = useMemo(() => {
    if (availableRooms && availableRooms.length > 0 && nights > 0) {
      return Number(availableRooms[0].price) * nights;
    }
    if (selectedCategory && nights > 0) {
      return Number(selectedCategory.price) * nights;
    }
    return 0;
  }, [availableRooms, selectedCategory, nights]);

  const distinctAvailableNights = useMemo(() => {
    if (!availableRooms) return 0;
    const set = new Set<string>();
    for (const room of availableRooms) {
      const key = new Date(room.dateOfAvailability).toISOString().slice(0, 10);
      if (key >= checkInDate && key < checkOutDate) {
        set.add(key);
      }
    }
    return set.size;
  }, [availableRooms, checkInDate, checkOutDate]);

  const handleCheckAvailability = async () => {
    setBookingError('');
    setPendingBooking(null);
    setBookingConfirmed(false);

    const categoryId = Number(selectedCategoryId);
    if (!Number.isInteger(categoryId) || categoryId <= 0) {
      setBookingError('Please select or enter a valid Room Category ID.');
      return;
    }
    if (nights <= 0) {
      setBookingError('Check-out date must be after check-in date.');
      return;
    }

    setCheckingAvail(true);
    try {
      const rooms = await hotelApi.getAvailableRooms(categoryId, checkInDate, checkOutDate);
      setAvailableRooms(rooms);
    } catch (err) {
      setBookingError(getErrorMessage(err, 'Could not check room availability.'));
      setAvailableRooms(null);
    } finally {
      setCheckingAvail(false);
    }
  };

  const handleReserve = async (e: React.FormEvent) => {
    e.preventDefault();
    setBookingError('');
    setBookingConfirmed(false);

    if (!isAuthenticated || !user) {
      navigate('/login', { state: { from: `/hotels/${hotelId}` } });
      return;
    }

    const categoryId = Number(selectedCategoryId);
    if (!Number.isInteger(categoryId) || categoryId <= 0) {
      setBookingError('Please choose a valid Room Category ID.');
      return;
    }
    if (nights <= 0) {
      setBookingError('Check-out date must be after check-in date.');
      return;
    }

    const amount = estimatedPrice > 0 ? estimatedPrice : 2500 * nights;
    setBookingBusy(true);
    try {
      const result = await bookingApi.createBooking({
        userId: user.id,
        hotelId,
        roomCategoryId: categoryId,
        bookingAmount: amount,
        totalGuest: Number(totalGuest) || 1,
        checkInDate: toISODateStart(checkInDate),
        checkOutDate: toISODateStart(checkOutDate),
      });
      setPendingBooking(result);
      showToast(`Booking #${result.bookingId} created! Confirm to finalize.`, 'success');
    } catch (err) {
      setBookingError(getErrorMessage(err, 'Failed to create booking.'));
    } finally {
      setBookingBusy(false);
    }
  };

  const handleConfirmPendingBooking = async () => {
    if (!pendingBooking) return;
    setConfirmingBooking(true);
    setBookingError('');
    try {
      await bookingApi.confirmBooking(pendingBooking.idempotencyKey);
      setBookingConfirmed(true);
      showToast(`Booking #${pendingBooking.bookingId} confirmed!`, 'success');
    } catch (err) {
      setBookingError(getErrorMessage(err, 'Failed to confirm booking.'));
    } finally {
      setConfirmingBooking(false);
    }
  };

  const handleCreateReview = async (values: { rating: number; comment: string; bookingId?: number }) => {
    if (!user || !values.bookingId) return;
    setReviewBusy(true);
    try {
      const created = await reviewApi.createReview({
        user_id: user.id,
        booking_id: values.bookingId,
        hotel_id: hotelId,
        rating: values.rating,
        comment: values.comment,
      });
      setReviews((prev) => [created, ...prev]);
      showToast('Review submitted. Thank you!', 'success');
    } catch (err) {
      showToast(getErrorMessage(err, 'Failed to submit review.'), 'error');
    } finally {
      setReviewBusy(false);
    }
  };

  const handleUpdateReview = async (values: { rating: number; comment: string }) => {
    if (!editingReview) return;
    setReviewBusy(true);
    try {
      const updated = await reviewApi.updateReview(editingReview.id, {
        rating: values.rating,
        comment: values.comment,
      });
      setReviews((prev) => prev.map((r) => (r.id === updated.id ? updated : r)));
      setEditingReview(null);
      showToast('Review updated.', 'success');
    } catch (err) {
      showToast(getErrorMessage(err, 'Failed to update review.'), 'error');
    } finally {
      setReviewBusy(false);
    }
  };

  const handleDeleteReview = async () => {
    if (!deleteTarget) return;
    setDeletingReview(true);
    try {
      await reviewApi.deleteReview(deleteTarget.id);
      setReviews((prev) => prev.filter((r) => r.id !== deleteTarget.id));
      setDeleteTarget(null);
      showToast('Review deleted.', 'info');
    } catch (err) {
      showToast(getErrorMessage(err, 'Failed to delete review.'), 'error');
    } finally {
      setDeletingReview(false);
    }
  };

  if (loading) return <LoadingSpinner label="Loading hotel details…" />;

  if (error || !hotel) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-12">
        <EmptyState
          title="Hotel not found"
          description={error || 'This property could not be found.'}
          action={
            <Link
              to="/"
              className="inline-flex min-h-11 items-center gap-2 rounded-lg bg-brand px-5 text-sm font-semibold text-white hover:bg-brand-hover"
            >
              <ArrowLeft className="h-4 w-4" aria-hidden="true" />
              Back to stays
            </Link>
          }
        />
      </div>
    );
  }

  const palette = getHotelPalette(hotel.id);
  const prefillBookingId = searchParams.get('reviewBooking') ?? '';

  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
      <Link
        to="/"
        className="inline-flex min-h-10 items-center gap-1.5 text-sm font-medium text-ink-muted hover:text-ink mb-4"
      >
        <ArrowLeft className="h-4 w-4" aria-hidden="true" />
        Back to all stays
      </Link>

      {/* Hero Banner */}
      <div
        className="relative overflow-hidden rounded-3xl p-8 sm:p-12 text-white shadow-sm"
        style={{ background: palette.bg }}
      >
        <div className="relative z-10 max-w-2xl">
          <span className="inline-flex items-center rounded-full bg-black/30 px-3 py-1 text-xs font-medium backdrop-blur-sm">
            {palette.label} · Hotel #{hotel.id}
          </span>
          <h1 className="mt-4 text-3xl sm:text-4xl font-bold tracking-tight">{hotel.name}</h1>
          <p className="mt-2 inline-flex items-center gap-1.5 text-white/90">
            <MapPin className="h-4 w-4 shrink-0" aria-hidden="true" />
            {hotel.address} — {hotel.location}
          </p>
          <div className="mt-4 inline-flex items-center gap-2 rounded-full bg-white px-3.5 py-1.5 text-ink">
            <StarRatingDisplay rating={hotel.rating} count={hotel.ratingCount} size="sm" />
          </div>
        </div>
      </div>

      <div className="mt-10 grid grid-cols-1 lg:grid-cols-3 gap-10 items-start">
        {/* Left column: room categories + reviews */}
        <div className="lg:col-span-2 space-y-10">
          <section aria-labelledby="categories-heading">
            <h2 id="categories-heading" className="text-xl font-bold text-ink">
              Room categories
            </h2>
            {categories.length === 0 ? (
              <p className="mt-2 text-sm text-ink-muted">
                No room categories were returned for this hotel. You can still enter a Room Category ID in the booking panel.
              </p>
            ) : (
              <fieldset className="mt-4">
                <legend className="visually-hidden">Select a room category</legend>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                  {categories.map((cat) => {
                    const selected = String(cat.id) === selectedCategoryId;
                    return (
                      <label
                        key={cat.id}
                        className={`flex cursor-pointer items-start gap-3 rounded-2xl border p-4 transition-colors ${
                          selected ? 'border-ink bg-surface ring-1 ring-ink' : 'border-line bg-white hover:border-ink-muted'
                        }`}
                      >
                        <input
                          type="radio"
                          name="roomCategory"
                          value={cat.id}
                          checked={selected}
                          onChange={() => {
                            setSelectedCategoryId(String(cat.id));
                            setAvailableRooms(null);
                          }}
                          className="mt-1 accent-brand"
                        />
                        <div className="flex-1">
                          <div className="flex items-center justify-between gap-2">
                            <span className="inline-flex items-center gap-1.5 font-semibold text-ink">
                              <BedDouble className="h-4 w-4 text-brand" aria-hidden="true" />
                              {cat.roomType}
                            </span>
                            <span className="text-xs font-medium text-ink-muted">ID #{cat.id}</span>
                          </div>
                          <p className="mt-1 text-sm font-semibold text-ink">
                            {formatCurrency(cat.price)} <span className="font-normal text-ink-muted">/ night</span>
                          </p>
                          <p className="mt-0.5 text-xs text-ink-muted">{cat.roomCount} total rooms</p>
                        </div>
                      </label>
                    );
                  })}
                </div>
              </fieldset>
            )}
          </section>

          {/* Reviews section */}
          <section aria-labelledby="reviews-heading" className="space-y-5 border-t border-line pt-8">
            <div className="flex items-center justify-between gap-4">
              <h2 id="reviews-heading" className="text-xl font-bold text-ink">
                Guest reviews ({reviews.length})
              </h2>
            </div>

            {isAuthenticated ? (
              editingReview ? (
                <ReviewForm
                  initialRating={editingReview.rating}
                  initialComment={editingReview.comment}
                  submitLabel="Save changes"
                  submitting={reviewBusy}
                  onSubmit={handleUpdateReview}
                  onCancel={() => setEditingReview(null)}
                />
              ) : (
                <ReviewForm
                  initialBookingId={prefillBookingId}
                  showBookingId
                  submitLabel="Submit review"
                  submitting={reviewBusy}
                  onSubmit={handleCreateReview}
                />
              )
            ) : (
              <p className="rounded-xl border border-line bg-surface p-4 text-sm text-ink-muted">
                <Link to="/login" state={{ from: `/hotels/${hotelId}` }} className="font-semibold text-brand underline">
                  Sign in
                </Link>{' '}
                to share a review for your stay.
              </p>
            )}

            {reviews.length === 0 ? (
              <p className="text-sm text-ink-muted">No reviews yet for this property. Be the first to review!</p>
            ) : (
              <div className="space-y-4">
                {reviews.map((review) => (
                  <ReviewCard
                    key={review.id}
                    review={review}
                    canManage={Boolean(user && (user.id === review.user_id || isAdmin))}
                    onEdit={(r) => setEditingReview(r)}
                    onDelete={(r) => setDeleteTarget(r)}
                  />
                ))}
              </div>
            )}
          </section>
        </div>

        {/* Right column: Booking & Availability Card */}
        <aside className="lg:sticky lg:top-24 rounded-2xl border border-line bg-white p-6 shadow-md">
          <div className="flex items-baseline justify-between gap-2 pb-4 border-b border-line">
            <div>
              <p className="text-2xl font-bold text-ink">
                {selectedCategory ? formatCurrency(selectedCategory.price) : 'Check price'}
              </p>
              <p className="text-xs text-ink-muted">per night (estimated)</p>
            </div>
            <StarRatingDisplay rating={hotel.rating} />
          </div>

          <form onSubmit={handleReserve} className="mt-5 space-y-4">
            {categories.length === 0 && (
              <div className="flex flex-col gap-1">
                <label htmlFor="manual-cat-id" className="text-xs font-semibold text-ink">
                  Room Category ID *
                </label>
                <input
                  id="manual-cat-id"
                  name="roomCategoryId"
                  type="text"
                  inputMode="numeric"
                  required
                  value={selectedCategoryId}
                  onChange={(e) => {
                    setSelectedCategoryId(e.target.value);
                    setAvailableRooms(null);
                  }}
                  placeholder="e.g. 2"
                  className="min-h-11 rounded-xl border border-ink-muted/50 px-3 text-ink"
                />
              </div>
            )}

            <div className="grid grid-cols-2 gap-3">
              <div className="flex flex-col gap-1">
                <label htmlFor="check-in" className="text-xs font-semibold text-ink inline-flex items-center gap-1">
                  <Calendar className="h-3.5 w-3.5" aria-hidden="true" />
                  Check-in
                </label>
                <input
                  id="check-in"
                  name="checkInDate"
                  type="date"
                  required
                  value={checkInDate}
                  onChange={(e) => {
                    setCheckInDate(e.target.value);
                    setAvailableRooms(null);
                  }}
                  className="min-h-11 rounded-xl border border-ink-muted/50 px-2.5 text-sm text-ink"
                />
              </div>

              <div className="flex flex-col gap-1">
                <label htmlFor="check-out" className="text-xs font-semibold text-ink inline-flex items-center gap-1">
                  <Calendar className="h-3.5 w-3.5" aria-hidden="true" />
                  Check-out
                </label>
                <input
                  id="check-out"
                  name="checkOutDate"
                  type="date"
                  required
                  value={checkOutDate}
                  onChange={(e) => {
                    setCheckOutDate(e.target.value);
                    setAvailableRooms(null);
                  }}
                  className="min-h-11 rounded-xl border border-ink-muted/50 px-2.5 text-sm text-ink"
                />
              </div>
            </div>

            <div className="flex flex-col gap-1">
              <label htmlFor="total-guest" className="text-xs font-semibold text-ink inline-flex items-center gap-1">
                <Users className="h-3.5 w-3.5" aria-hidden="true" />
                Guests
              </label>
              <input
                id="total-guest"
                name="totalGuest"
                type="number"
                min={1}
                max={10}
                value={totalGuest}
                onChange={(e) => setTotalGuest(e.target.value)}
                className="min-h-11 rounded-xl border border-ink-muted/50 px-3 text-ink"
              />
            </div>

            <button
              type="button"
              onClick={handleCheckAvailability}
              disabled={checkingAvail}
              className="min-h-11 w-full rounded-xl border border-ink bg-white px-4 text-sm font-semibold text-ink hover:bg-surface disabled:opacity-60"
            >
              {checkingAvail ? 'Checking availability…' : 'Check availability'}
            </button>

            {availableRooms !== null && (
              <div
                role="status"
                className={`rounded-xl border px-3.5 py-3 text-sm ${
                  distinctAvailableNights >= nights && nights > 0
                    ? 'border-green-200 bg-success-bg text-success'
                    : 'border-amber-200 bg-amber-50 text-amber-900'
                }`}
              >
                {distinctAvailableNights >= nights && nights > 0 ? (
                  <p className="font-medium">
                    Available for all {nights} {nights === 1 ? 'night' : 'nights'} ({availableRooms.length} room slots found).
                  </p>
                ) : (
                  <p className="font-medium">
                    Only {distinctAvailableNights} of {nights} requested nights have an open room slot.
                  </p>
                )}
              </div>
            )}

            {nights > 0 && estimatedPrice > 0 && (
              <div className="rounded-xl bg-surface p-3.5 text-sm space-y-1.5">
                <div className="flex justify-between text-ink-muted">
                  <span>{formatCurrency(estimatedPrice / nights)} × {nights} {nights === 1 ? 'night' : 'nights'}</span>
                  <span>{formatCurrency(estimatedPrice)}</span>
                </div>
                <div className="flex justify-between font-bold text-ink border-t border-line pt-1.5">
                  <span>Total</span>
                  <span>{formatCurrency(estimatedPrice)}</span>
                </div>
              </div>
            )}

            {bookingError && (
              <p role="alert" className="rounded-xl border border-red-200 bg-danger-bg px-3.5 py-2.5 text-xs font-medium text-danger">
                Error: {bookingError}
              </p>
            )}

            <button
              type="submit"
              disabled={bookingBusy}
              className="min-h-12 w-full rounded-xl bg-brand px-4 text-sm font-semibold text-white hover:bg-brand-hover disabled:opacity-60"
            >
              {bookingBusy
                ? 'Creating reservation…'
                : isAuthenticated
                  ? estimatedPrice > 0
                    ? `Reserve stay · ${formatCurrency(estimatedPrice)}`
                    : 'Reserve stay'
                  : 'Sign in to reserve'}
            </button>
          </form>

          {pendingBooking && (
            <div className="mt-5 rounded-xl border border-line bg-surface p-4 space-y-3">
              {bookingConfirmed ? (
                <div className="flex items-start gap-2 text-success text-sm font-medium">
                  <CheckCircle2 className="h-5 w-5 shrink-0 mt-0.5" aria-hidden="true" />
                  <div>
                    <p>Booking #{pendingBooking.bookingId} confirmed!</p>
                    <Link to="/bookings" className="underline text-xs">
                      View in My Bookings
                    </Link>
                  </div>
                </div>
              ) : (
                <>
                  <p className="text-sm font-semibold text-ink">
                    Reservation #{pendingBooking.bookingId} held
                  </p>
                  <p className="text-xs text-ink-muted break-all">
                    Idempotency key: <code className="bg-white border border-line rounded px-1">{pendingBooking.idempotencyKey}</code>
                  </p>
                  <button
                    type="button"
                    onClick={handleConfirmPendingBooking}
                    disabled={confirmingBooking}
                    className="min-h-11 w-full rounded-xl bg-ink px-4 text-sm font-semibold text-white hover:bg-black disabled:opacity-60"
                  >
                    {confirmingBooking ? 'Confirming…' : 'Confirm booking now'}
                  </button>
                </>
              )}
            </div>
          )}
        </aside>
      </div>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title="Delete this review?"
        description="This will remove the review from the hotel listing."
        confirmLabel="Delete review"
        destructive
        busy={deletingReview}
        onConfirm={handleDeleteReview}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  );
}
