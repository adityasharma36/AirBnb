export function LoadingSpinner({ label = 'Loading…' }: { label?: string }) {
  return (
    <div className="flex flex-col items-center justify-center py-16 gap-3" role="status">
      <div
        className="h-9 w-9 animate-spin rounded-full border-3 border-line border-t-brand"
        aria-hidden="true"
      />
      <span className="text-sm text-ink-muted">{label}</span>
    </div>
  );
}
