import { useState } from 'react';
import { Link, NavLink, useNavigate } from 'react-router-dom';
import { Compass, Menu, Shield, User, X, LogOut, CalendarCheck } from 'lucide-react';
import { useAuth } from '../../context/AuthContext';
import { useToast } from '../../context/ToastContext';

export function Navbar() {
  const { user, isAuthenticated, isAdmin, logout } = useAuth();
  const { showToast } = useToast();
  const navigate = useNavigate();
  const [menuOpen, setMenuOpen] = useState(false);

  const handleLogout = async () => {
    try {
      await logout();
      setMenuOpen(false);
      showToast('Signed out successfully.', 'info');
      navigate('/');
    } catch {
      showToast('Signed out locally.', 'info');
      navigate('/');
    }
  };

  const navLinkClass =
    'nav-link inline-flex min-h-10 items-center gap-1.5 rounded-full px-3.5 py-2 text-sm font-medium text-ink-muted hover:bg-surface hover:text-ink transition-colors';

  return (
    <header className="sticky top-0 z-40 border-b border-line bg-white/95 backdrop-blur-sm">
      <div className="mx-auto flex h-18 max-w-7xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
        <Link
          to="/"
          className="inline-flex items-center gap-2 text-brand font-bold text-xl tracking-tight shrink-0"
        >
          <Compass className="h-7 w-7" aria-hidden="true" />
          <span>staynest</span>
        </Link>

        {/* Desktop navigation */}
        <nav aria-label="Primary" className="hidden md:flex items-center gap-1">
          <NavLink to="/" end className={navLinkClass}>
            Explore
          </NavLink>
          {isAuthenticated && (
            <>
              <NavLink to="/bookings" className={navLinkClass}>
                <CalendarCheck className="h-4 w-4" aria-hidden="true" />
                My Bookings
              </NavLink>
              <NavLink to="/profile" className={navLinkClass}>
                <User className="h-4 w-4" aria-hidden="true" />
                Profile
              </NavLink>
            </>
          )}
          {isAdmin && (
            <NavLink to="/admin" className={navLinkClass}>
              <Shield className="h-4 w-4 text-brand" aria-hidden="true" />
              Admin
            </NavLink>
          )}
        </nav>

        {/* Desktop right actions */}
        <div className="hidden md:flex items-center gap-2 shrink-0">
          {isAuthenticated ? (
            <div className="flex items-center gap-2">
              <span className="text-sm text-ink-muted">
                Hi, <span className="font-semibold text-ink">{user?.username}</span>
              </span>
              <button
                type="button"
                onClick={handleLogout}
                className="inline-flex min-h-10 items-center gap-1.5 rounded-full border border-line bg-white px-4 py-2 text-sm font-medium text-ink hover:bg-surface"
              >
                <LogOut className="h-4 w-4" aria-hidden="true" />
                Sign out
              </button>
            </div>
          ) : (
            <>
              <Link
                to="/login"
                className="inline-flex min-h-10 items-center rounded-full px-4 py-2 text-sm font-medium text-ink hover:bg-surface"
              >
                Sign in
              </Link>
              <Link
                to="/register"
                className="inline-flex min-h-10 items-center rounded-full bg-brand px-4 py-2 text-sm font-semibold text-white hover:bg-brand-hover"
              >
                Create account
              </Link>
            </>
          )}
        </div>

        {/* Mobile menu button */}
        <button
          type="button"
          onClick={() => setMenuOpen((prev) => !prev)}
          aria-expanded={menuOpen}
          aria-controls="mobile-nav"
          className="inline-flex md:hidden min-h-11 min-w-11 items-center justify-center rounded-full border border-line bg-white text-ink hover:bg-surface"
        >
          {menuOpen ? <X className="h-5 w-5" aria-hidden="true" /> : <Menu className="h-5 w-5" aria-hidden="true" />}
          <span className="visually-hidden">{menuOpen ? 'Close menu' : 'Open menu'}</span>
        </button>
      </div>

      {/* Mobile navigation drawer */}
      {menuOpen && (
        <nav
          id="mobile-nav"
          aria-label="Mobile"
          className="md:hidden border-t border-line bg-white px-4 py-4 shadow-md"
        >
          <ul className="flex flex-col gap-1">
            <li>
              <NavLink
                to="/"
                end
                onClick={() => setMenuOpen(false)}
                className="nav-link flex min-h-11 items-center rounded-lg px-3 text-base font-medium text-ink hover:bg-surface"
              >
                Explore
              </NavLink>
            </li>
            {isAuthenticated ? (
              <>
                <li>
                  <NavLink
                    to="/bookings"
                    onClick={() => setMenuOpen(false)}
                    className="nav-link flex min-h-11 items-center gap-2 rounded-lg px-3 text-base font-medium text-ink hover:bg-surface"
                  >
                    <CalendarCheck className="h-4 w-4" aria-hidden="true" />
                    My Bookings
                  </NavLink>
                </li>
                <li>
                  <NavLink
                    to="/profile"
                    onClick={() => setMenuOpen(false)}
                    className="nav-link flex min-h-11 items-center gap-2 rounded-lg px-3 text-base font-medium text-ink hover:bg-surface"
                  >
                    <User className="h-4 w-4" aria-hidden="true" />
                    Profile
                  </NavLink>
                </li>
                {isAdmin && (
                  <li>
                    <NavLink
                      to="/admin"
                      onClick={() => setMenuOpen(false)}
                      className="nav-link flex min-h-11 items-center gap-2 rounded-lg px-3 text-base font-medium text-ink hover:bg-surface"
                    >
                      <Shield className="h-4 w-4 text-brand" aria-hidden="true" />
                      Admin Dashboard
                    </NavLink>
                  </li>
                )}
                <li className="pt-2 border-t border-line mt-2">
                  <button
                    type="button"
                    onClick={handleLogout}
                    className="flex min-h-11 w-full items-center gap-2 rounded-lg px-3 text-base font-medium text-danger hover:bg-danger-bg"
                  >
                    <LogOut className="h-4 w-4" aria-hidden="true" />
                    Sign out ({user?.username})
                  </button>
                </li>
              </>
            ) : (
              <>
                <li>
                  <Link
                    to="/login"
                    onClick={() => setMenuOpen(false)}
                    className="flex min-h-11 items-center rounded-lg px-3 text-base font-medium text-ink hover:bg-surface"
                  >
                    Sign in
                  </Link>
                </li>
                <li className="pt-1">
                  <Link
                    to="/register"
                    onClick={() => setMenuOpen(false)}
                    className="flex min-h-11 items-center justify-center rounded-lg bg-brand px-4 text-base font-semibold text-white hover:bg-brand-hover"
                  >
                    Create account
                  </Link>
                </li>
              </>
            )}
          </ul>
        </nav>
      )}
    </header>
  );
}
