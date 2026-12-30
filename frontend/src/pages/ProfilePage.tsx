import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { LogOut, RefreshCw, Shield, User as UserIcon } from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { useToast } from '../context/ToastContext';
import { reviewApi } from '../api/review.api';
import type { Review } from '../types/review';
import { formatDate, getErrorMessage } from '../utils/format';
import { StarRatingDisplay } from '../components/common/StarRating';

export function ProfilePage() {
  const { user, roles, isAdmin, refreshSession, logout } = useAuth();
  const { showToast } = useToast();
  const [refreshing, setRefreshing] = useState(false);
  const [reviews, setReviews] = useState<Review[]>([]);

  useEffect(() => {
    if (!user) return;
    reviewApi.getReviewsByUser(user.id).then(setReviews).catch(() => setReviews([]));
  }, [user]);

  const handleRefreshToken = async () => {
    setRefreshing(true);
    try {
      await refreshSession();
      showToast('Access & refresh tokens rotated successfully.', 'success');
    } catch (err) {
      showToast(getErrorMessage(err, 'Failed to refresh session.'), 'error');
    } finally {
      setRefreshing(false);
    }
  };

  if (!user) return null;

  return (
    <div className="mx-auto max-w-4xl px-4 py-8 sm:px-6 lg:px-8 space-y-8">
      <div className="rounded-2xl border border-line bg-white p-6 sm:p-8 shadow-xs">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div className="flex items-center gap-4">
            <div className="flex h-16 w-16 items-center justify-center rounded-full bg-brand-soft text-brand">
              <UserIcon className="h-8 w-8" aria-hidden="true" />
            </div>
            <div>
              <h1 className="text-2xl font-bold text-ink">{user.username}</h1>
              <p className="text-sm text-ink-muted">{user.email}</p>
              <p className="mt-1 text-xs text-ink-muted">User ID: #{user.id} · Member since {formatDate(user.created_at)}</p>
            </div>
          </div>

          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              onClick={handleRefreshToken}
              disabled={refreshing}
              className="inline-flex min-h-10 items-center gap-1.5 rounded-xl border border-line bg-white px-4 text-sm font-medium text-ink hover:bg-surface disabled:opacity-60"
            >
              <RefreshCw className={`h-4 w-4 ${refreshing ? 'animate-spin' : ''}`} aria-hidden="true" />
              Rotate token
            </button>
            <button
              type="button"
              onClick={() => logout()}
              className="inline-flex min-h-10 items-center gap-1.5 rounded-xl border border-red-200 bg-white px-4 text-sm font-medium text-danger hover:bg-danger-bg"
            >
              <LogOut className="h-4 w-4" aria-hidden="true" />
              Sign out
            </button>
          </div>
        </div>

        <div className="mt-6 border-t border-line pt-5">
          <h2 className="text-sm font-semibold text-ink">Assigned roles</h2>
          <div className="mt-2.5 flex flex-wrap gap-2">
            {roles.length > 0 ? (
              roles.map((role) => (
                <span
                  key={role.Id}
                  className="inline-flex items-center gap-1.5 rounded-full border border-line bg-surface px-3 py-1 text-xs font-semibold text-ink"
                >
                  {role.Name.toLowerCase() === 'admin' && <Shield className="h-3.5 w-3.5 text-brand" aria-hidden="true" />}
                  {role.Name}
                </span>
              ))
            ) : (
              <span className="text-sm text-ink-muted">No roles returned yet.</span>
            )}
          </div>
          {isAdmin && (
            <Link
              to="/admin"
              className="mt-4 inline-flex min-h-10 items-center gap-1.5 rounded-xl bg-brand px-4 text-sm font-semibold text-white hover:bg-brand-hover"
            >
              <Shield className="h-4 w-4" aria-hidden="true" />
              Open Admin Dashboard
            </Link>
          )}
        </div>
      </div>

      <section aria-labelledby="my-reviews-heading" className="space-y-4">
        <h2 id="my-reviews-heading" className="text-xl font-bold text-ink">
          Your reviews ({reviews.length})
        </h2>
        {reviews.length === 0 ? (
          <p className="rounded-xl border border-dashed border-line bg-surface/60 p-6 text-sm text-ink-muted">
            You haven’t written any reviews yet. Visit a hotel or your bookings page to share feedback.
          </p>
        ) : (
          <div className="space-y-3">
            {reviews.map((review) => (
              <article key={review.id} className="rounded-2xl border border-line bg-white p-5">
                <div className="flex items-center justify-between gap-2">
                  <Link to={`/hotels/${review.hotel_id}`} className="text-sm font-semibold text-brand hover:underline">
                    Hotel #{review.hotel_id} · Booking #{review.booking_id}
                  </Link>
                  <StarRatingDisplay rating={review.rating} />
                </div>
                <p className="mt-2 text-sm text-ink">{review.comment}</p>
                <p className="mt-1.5 text-xs text-ink-muted">{formatDate(review.created_at)}</p>
              </article>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
