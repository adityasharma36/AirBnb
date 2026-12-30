import { Pencil, Trash2 } from 'lucide-react';
import type { Review } from '../../types/review';
import { formatDate } from '../../utils/format';
import { StarRatingDisplay } from '../common/StarRating';

interface ReviewCardProps {
  review: Review;
  canManage: boolean;
  onEdit: (review: Review) => void;
  onDelete: (review: Review) => void;
}

export function ReviewCard({ review, canManage, onEdit, onDelete }: ReviewCardProps) {
  return (
    <article className="rounded-2xl border border-line bg-white p-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <div className="flex items-center gap-2 flex-wrap">
            <span className="inline-flex h-8 w-8 items-center justify-center rounded-full bg-brand-soft text-xs font-bold text-brand">
              U{review.user_id}
            </span>
            <p className="text-sm font-semibold text-ink">Guest #{review.user_id}</p>
            <span className="text-xs text-ink-muted">· Booking #{review.booking_id}</span>
          </div>
          <p className="mt-1 text-xs text-ink-muted">{formatDate(review.created_at)}</p>
        </div>

        <StarRatingDisplay rating={review.rating} size="sm" />
      </div>

      <p className="mt-3 text-sm leading-relaxed text-ink whitespace-pre-wrap">{review.comment}</p>

      {canManage && (
        <div className="mt-4 flex items-center gap-2 border-t border-surface pt-3">
          <button
            type="button"
            onClick={() => onEdit(review)}
            className="inline-flex min-h-9 items-center gap-1.5 rounded-lg border border-line px-3 text-xs font-medium text-ink hover:bg-surface"
          >
            <Pencil className="h-3.5 w-3.5" aria-hidden="true" />
            Edit review
          </button>
          <button
            type="button"
            onClick={() => onDelete(review)}
            className="inline-flex min-h-9 items-center gap-1.5 rounded-lg border border-red-200 px-3 text-xs font-medium text-danger hover:bg-danger-bg"
          >
            <Trash2 className="h-3.5 w-3.5" aria-hidden="true" />
            Delete review
          </button>
        </div>
      )}
    </article>
  );
}
