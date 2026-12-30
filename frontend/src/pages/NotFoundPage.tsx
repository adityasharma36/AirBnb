import { Link } from 'react-router-dom';
import { EmptyState } from '../components/common/EmptyState';

export function NotFoundPage() {
  return (
    <div className="mx-auto max-w-2xl px-4 py-16">
      <EmptyState
        title="Page not found"
        description="The page you’re looking for doesn’t exist or may have moved."
        action={
          <Link
            to="/"
            className="inline-flex min-h-11 items-center rounded-lg bg-brand px-5 text-sm font-semibold text-white hover:bg-brand-hover"
          >
            Back to stays
          </Link>
        }
      />
    </div>
  );
}
