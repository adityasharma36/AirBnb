import { useId, useState } from 'react';
import { Eye, EyeOff } from 'lucide-react';

interface PasswordInputProps {
  id: string;
  name: string;
  label: string;
  value: string;
  onChange: (value: string) => void;
  autoComplete: 'current-password' | 'new-password';
  minLength?: number;
  hint?: string;
  error?: string;
  required?: boolean;
  enterKeyHint?: 'next' | 'done';
}

export function PasswordInput({
  id,
  name,
  label,
  value,
  onChange,
  autoComplete,
  minLength,
  hint,
  error,
  required = true,
  enterKeyHint = 'done',
}: PasswordInputProps) {
  const [visible, setVisible] = useState(false);
  const hintId = useId();
  const errorId = useId();

  const describedBy = [hint ? hintId : '', error ? errorId : ''].filter(Boolean).join(' ') || undefined;

  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="text-sm font-medium text-ink">
        {label}
        {required && <span className="ml-0.5 text-danger" aria-hidden="true">*</span>}
      </label>

      {hint && (
        <span id={hintId} className="text-xs text-ink-muted">
          {hint}
        </span>
      )}

      <div className="relative">
        <input
          id={id}
          name={name}
          type={visible ? 'text' : 'password'}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          autoComplete={autoComplete}
          minLength={minLength}
          required={required}
          enterKeyHint={enterKeyHint}
          aria-invalid={error ? 'true' : 'false'}
          aria-describedby={describedBy}
          className="min-h-12 w-full rounded-xl border border-ink-muted/50 bg-white px-3.5 pr-12 text-ink placeholder:text-ink-muted/70 focus:border-ink"
        />
        <button
          type="button"
          onClick={() => setVisible((prev) => !prev)}
          aria-pressed={visible}
          aria-label={visible ? 'Hide password' : 'Show password'}
          className="absolute inset-y-0 right-1 flex items-center justify-center rounded-lg px-2.5 text-ink-muted hover:text-ink"
        >
          {visible ? <EyeOff className="h-5 w-5" aria-hidden="true" /> : <Eye className="h-5 w-5" aria-hidden="true" />}
        </button>
      </div>

      {error && (
        <p id={errorId} className="text-xs font-medium text-danger">
          Error: {error}
        </p>
      )}
    </div>
  );
}
