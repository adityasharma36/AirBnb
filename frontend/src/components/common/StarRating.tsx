import { Star } from 'lucide-react';

interface StarRatingDisplayProps {
  rating: number | null;
  count?: number | null;
  size?: 'sm' | 'md';
}

export function StarRatingDisplay({ rating, count, size = 'sm' }: StarRatingDisplayProps) {
  const iconSize = size === 'sm' ? 'h-4 w-4' : 'h-5 w-5';
  const textSize = size === 'sm' ? 'text-sm' : 'text-base';

  if (rating === null || rating === undefined) {
    return <span className={`${textSize} text-ink-muted`}>New</span>;
  }

  return (
    <span className={`inline-flex items-center gap-1 ${textSize} font-medium text-ink`}>
      <Star className={`${iconSize} fill-ink text-ink`} aria-hidden="true" />
      <span>{Number(rating).toFixed(1)}</span>
      {count !== undefined && count !== null && (
        <span className="text-ink-muted font-normal">({count})</span>
      )}
    </span>
  );
}

interface StarRatingInputProps {
  value: number;
  onChange: (value: number) => void;
  idPrefix: string;
}

export function StarRatingInput({ value, onChange, idPrefix }: StarRatingInputProps) {
  return (
    <fieldset className="flex flex-col gap-1.5">
      <legend className="text-sm font-medium text-ink mb-1">
        Rating <span className="text-danger" aria-hidden="true">*</span>
      </legend>
      <div className="flex items-center gap-1">
        {[1, 2, 3, 4, 5].map((star) => {
          const inputId = `${idPrefix}-star-${star}`;
          const active = star <= value;
          return (
            <label
              key={star}
              htmlFor={inputId}
              className="flex min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-lg border border-transparent hover:bg-surface has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-ink"
            >
              <input
                id={inputId}
                type="radio"
                name={`${idPrefix}-rating`}
                value={star}
                checked={value === star}
                onChange={() => onChange(star)}
                className="visually-hidden"
              />
              <Star
                className={`h-6 w-6 transition-colors ${active ? 'fill-brand text-brand' : 'text-line'}`}
                aria-hidden="true"
              />
              <span className="visually-hidden">{star} {star === 1 ? 'star' : 'stars'}</span>
            </label>
          );
        })}
        <span className="ml-2 text-sm text-ink-muted font-medium">{value} / 5</span>
      </div>
    </fieldset>
  );
}
