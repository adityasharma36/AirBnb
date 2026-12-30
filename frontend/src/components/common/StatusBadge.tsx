import type { BookingStatus } from '../../types/booking';

export function BookingStatusBadge({ status }: { status: BookingStatus }) {
  const styles =
    status === 'CONFIRM'
      ? 'bg-success-bg text-success border-green-200'
      : status === 'CANCELLED'
        ? 'bg-danger-bg text-danger border-red-200'
        : 'bg-amber-50 text-amber-800 border-amber-200';

  const label =
    status === 'CONFIRM' ? 'Confirmed' : status === 'CANCELLED' ? 'Cancelled' : 'Pending';

  return (
    <span className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold ${styles}`}>
      {label}
    </span>
  );
}
