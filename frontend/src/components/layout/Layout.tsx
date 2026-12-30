import type { ReactNode } from 'react';
import { Navbar } from './Navbar';

export function Layout({ children }: { children: ReactNode }) {
  return (
    <div className="min-h-dvh flex flex-col bg-white">
      <a
        href="#main-content"
        className="visually-hidden fixed left-4 top-4 z-50 rounded-lg bg-ink px-4 py-2 text-sm font-semibold text-white shadow-lg"
      >
        Skip to main content
      </a>

      <Navbar />

      <main id="main-content" tabIndex={-1} className="flex-1 focus:outline-none">
        {children}
      </main>

      <footer className="mt-16 border-t border-line bg-surface">
        <div className="mx-auto flex max-w-7xl flex-col sm:flex-row items-start sm:items-center justify-between gap-4 px-4 py-8 sm:px-6 lg:px-8 text-sm text-ink-muted">
          <p>© {new Date().getFullYear()} StayNest · Powered by Proxy, Auth, Hotel, Booking, Review &amp; Notification microservices.</p>
          <p className="text-xs">Gateway: <code className="rounded bg-white border border-line px-1.5 py-0.5">/api/v1</code></p>
        </div>
      </footer>
    </div>
  );
}
