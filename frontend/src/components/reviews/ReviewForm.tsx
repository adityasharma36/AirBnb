import { useEffect, useId, useState } from 'react';
import { StarRatingInput } from '../common/StarRating';

interface ReviewFormProps {
  initialRating?: number;
  initialComment?: string;
  initialBookingId?: string;
  showBookingId?: boolean;
  submitLabel: string;
  submitting?: boolean;
  onSubmit: (values: { rating: number; comment: string; bookingId?: number }) => Promise<void>;
  onCancel?: () => void;
}

export function ReviewForm({
  initialRating = 5,
  initialComment = '',
  initialBookingId = '',
  showBookingId = false,
  submitLabel,
  submitting = false,
  onSubmit,
  onCancel,
}: ReviewFormProps) {
  const formId = useId();
  const [rating, setRating] = useState(initialRating);
  const [comment, setComment] = useState(initialComment);
  const [bookingId, setBookingId] = useState(initialBookingId);
  const [error, setError] = useState('');

  useEffect(() => {
    setRating(initialRating);
    setComment(initialComment);
    setBookingId(initialBookingId);
  }, [initialRating, initialComment, initialBookingId]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    const trimmed = comment.trim();
    if (!trimmed) {
      setError('Please write a short comment about your stay.');
      return;
    }

    if (showBookingId) {
      const parsedId = Number(bookingId);
      if (!Number.isInteger(parsedId) || parsedId <= 0) {
        setError('Please enter a valid Booking ID.');
        return;
      }
      await onSubmit({ rating, comment: trimmed, bookingId: parsedId });
      setComment('');
      setBookingId('');
      setRating(5);
      return;
    }

    await onSubmit({ rating, comment: trimmed });
  };

  return (
    <form onSubmit={handleSubmit} className="rounded-2xl border border-line bg-surface/60 p-5 space-y-4">
      <StarRatingInput value={rating} onChange={setRating} idPrefix={formId} />

      {showBookingId && (
        <div className="flex flex-col gap-1.5">
          <label htmlFor={`${formId}-booking`} className="text-sm font-medium text-ink">
            Booking ID <span className="text-danger" aria-hidden="true">*</span>
          </label>
          <span className="text-xs text-ink-muted">Use your booking ID from My Bookings.</span>
          <input
            id={`${formId}-booking`}
            name="bookingId"
            type="text"
            inputMode="numeric"
            pattern="\d+"
            required
            value={bookingId}
            onChange={(e) => setBookingId(e.target.value)}
            className="min-h-11 max-w-xs rounded-xl border border-ink-muted/50 bg-white px-3.5 text-ink"
          />
        </div>
      )}

      <div className="flex flex-col gap-1.5">
        <label htmlFor={`${formId}-comment`} className="text-sm font-medium text-ink">
          Your review <span className="text-danger" aria-hidden="true">*</span>
        </label>
        <textarea
          id={`${formId}-comment`}
          name="comment"
          rows={3}
          required
          maxLength={1000}
          value={comment}
          onChange={(e) => {
            setComment(e.target.value);
            if (error) setError('');
          }}
          placeholder="Share what stood out about the location, cleanliness, and service…"
          className="w-full rounded-xl border border-ink-muted/50 bg-white px-3.5 py-2.5 text-ink resize-y"
        />
      </div>

      {error && (
        <p role="alert" className="text-xs font-medium text-danger">
          Error: {error}
        </p>
      )}

      <div className="flex flex-wrap items-center gap-2">
        <button
          type="submit"
          disabled={submitting}
          className="min-h-11 rounded-xl bg-brand px-5 text-sm font-semibold text-white hover:bg-brand-hover disabled:opacity-60"
        >
          {submitting ? 'Saving…' : submitLabel}
        </button>
        {onCancel && (
          <button
            type="button"
            onClick={onCancel}
            disabled={submitting}
            className="min-h-11 rounded-xl border border-line bg-white px-4 text-sm font-medium text-ink hover:bg-surface"
          >
            Cancel
          </button>
        )}
      </div>
    </form>
  );
}
