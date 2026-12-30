import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Compass } from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { useToast } from '../context/ToastContext';
import { getErrorMessage } from '../utils/format';
import { PasswordInput } from '../components/common/PasswordInput';

export function RegisterPage() {
  const { register, login } = useAuth();
  const { showToast } = useToast();
  const navigate = useNavigate();

  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setSubmitting(true);
    try {
      await register({
        username: username.trim(),
        email: email.trim(),
        password,
      });
      await login({ email: email.trim(), password });
      showToast('Account created! Default user role assigned.', 'success');
      navigate('/', { replace: true });
    } catch (err) {
      setError(getErrorMessage(err, 'Could not create your account.'));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="mx-auto max-w-md px-4 py-14 sm:px-6">
      <div className="rounded-2xl border border-line bg-white p-7 shadow-sm">
        <div className="flex items-center gap-2 text-brand mb-4">
          <Compass className="h-6 w-6" aria-hidden="true" />
          <span className="font-bold text-lg">staynest</span>
        </div>

        <h1 className="text-2xl font-bold text-ink">Create account</h1>
        <p className="mt-1 text-sm text-ink-muted">
          Sign up to reserve stays and share reviews. New accounts automatically receive the <strong className="text-ink">user</strong> role.
        </p>

        <form onSubmit={handleSubmit} className="mt-6 space-y-5">
          <div className="flex flex-col gap-1.5">
            <label htmlFor="register-username" className="text-sm font-medium text-ink">
              Username <span className="text-danger" aria-hidden="true">*</span>
            </label>
            <input
              id="register-username"
              name="username"
              type="text"
              autoComplete="username"
              spellCheck={false}
              autoCapitalize="none"
              enterKeyHint="next"
              required
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              className="min-h-12 w-full rounded-xl border border-ink-muted/50 bg-white px-3.5 text-ink focus:border-ink"
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <label htmlFor="register-email" className="text-sm font-medium text-ink">
              Email address <span className="text-danger" aria-hidden="true">*</span>
            </label>
            <input
              id="register-email"
              name="email"
              type="email"
              autoComplete="email"
              spellCheck={false}
              autoCapitalize="none"
              enterKeyHint="next"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="min-h-12 w-full rounded-xl border border-ink-muted/50 bg-white px-3.5 text-ink focus:border-ink"
            />
          </div>

          <PasswordInput
            id="register-password"
            name="password"
            label="Password"
            hint="Use at least 8 characters."
            value={password}
            onChange={setPassword}
            autoComplete="new-password"
            minLength={8}
          />

          {error && (
            <p role="alert" className="rounded-xl border border-red-200 bg-danger-bg px-3.5 py-2.5 text-sm font-medium text-danger">
              Error: {error}
            </p>
          )}

          <button
            type="submit"
            disabled={submitting}
            className="min-h-12 w-full rounded-xl bg-brand px-4 text-sm font-semibold text-white hover:bg-brand-hover disabled:opacity-60"
          >
            {submitting ? 'Creating account…' : 'Create account'}
          </button>
        </form>

        <p className="mt-6 text-center text-sm text-ink-muted">
          Already have an account?{' '}
          <Link to="/login" className="font-semibold text-brand hover:underline">
            Sign in
          </Link>
        </p>
      </div>
    </div>
  );
}
