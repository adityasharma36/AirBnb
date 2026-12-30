import { Link } from 'react-router-dom';
import { MapPin, Building2 } from 'lucide-react';
import type { Hotel } from '../../types/hotel';
import { getHotelPalette } from '../../utils/hotelArtwork';
import { StarRatingDisplay } from '../common/StarRating';

export function HotelCard({ hotel }: { hotel: Hotel }) {
  const palette = getHotelPalette(hotel.id);

  return (
    <article className="group flex flex-col">
      <Link
        to={`/hotels/${hotel.id}`}
        className="block overflow-hidden rounded-2xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ink"
      >
        <div
          className="relative aspect-[4/3] w-full overflow-hidden rounded-2xl transition-transform duration-300 group-hover:scale-[1.02]"
          style={{ background: palette.bg }}
        >
          {/* Decorative architectural pattern */}
          <svg
            aria-hidden="true"
            viewBox="0 0 400 300"
            className="absolute inset-0 h-full w-full opacity-25"
            preserveAspectRatio="xMidYMid slice"
          >
            <circle cx="330" cy="70" r="90" fill={palette.accentLight} />
            <circle cx="70" cy="250" r="110" fill={palette.accentLight} />
            <rect x="30" y="185" width="85" height="120" rx="8" fill={palette.accentLight} />
            <rect x="135" y="140" width="100" height="165" rx="8" fill={palette.accentLight} />
            <rect x="255" y="165" width="110" height="140" rx="8" fill={palette.accentLight} />
          </svg>

          <div className="relative z-10 flex h-full flex-col justify-between p-4 text-white">
            <div className="flex items-center justify-between gap-2">
              <span className="inline-flex items-center gap-1 rounded-full bg-black/30 px-2.5 py-1 text-xs font-medium backdrop-blur-sm">
                <Building2 className="h-3.5 w-3.5" aria-hidden="true" />
                {palette.label}
              </span>
              <span className="rounded-full bg-white/90 px-2.5 py-0.5 text-xs font-semibold text-ink">
                #{hotel.id}
              </span>
            </div>

            <div>
              <p className="text-xl font-bold leading-tight drop-shadow-sm line-clamp-2">
                {hotel.name}
              </p>
              <p className="mt-1 inline-flex items-center gap-1 text-xs text-white/90">
                <MapPin className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                <span className="line-clamp-1">{hotel.location}</span>
              </p>
            </div>
          </div>
        </div>

        <div className="mt-3 flex items-start justify-between gap-2">
          <div className="min-w-0">
            <h2 className="text-[15px] font-semibold text-ink truncate group-hover:text-brand transition-colors">
              {hotel.name}
            </h2>
            <p className="text-sm text-ink-muted truncate">{hotel.address}</p>
            <p className="text-sm text-ink-muted truncate">{hotel.location}</p>
          </div>
          <div className="shrink-0 pt-0.5">
            <StarRatingDisplay rating={hotel.rating} count={hotel.ratingCount} />
          </div>
        </div>
      </Link>
    </article>
  );
}
