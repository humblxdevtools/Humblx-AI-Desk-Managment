import * as React from 'react';
import { cn } from '../../lib/ui.js';

// shadcn-style Input, Textarea, Label and Select on the measured control heights and radii.
const Input = React.forwardRef(function Input({ className, type = 'text', ...props }, ref) {
  return (
    <input
      type={type}
      ref={ref}
      className={cn(
        'flex h-9 w-full rounded-md border border-input bg-card px-3 py-1 text-body shadow-sm transition-colors',
        'placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
        'disabled:cursor-not-allowed disabled:opacity-50',
        className
      )}
      {...props}
    />
  );
});

const Textarea = React.forwardRef(function Textarea({ className, rows = 2, ...props }, ref) {
  return (
    <textarea
      rows={rows}
      ref={ref}
      className={cn(
        'flex w-full rounded-lg border border-input bg-card px-3 py-2 text-body shadow-sm transition-colors',
        'min-h-[46px] max-h-[140px] resize-y placeholder:text-muted-foreground',
        'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
        'disabled:cursor-not-allowed disabled:opacity-50',
        className
      )}
      {...props}
    />
  );
});

const Select = React.forwardRef(function Select({ className, children, ...props }, ref) {
  return (
    <select
      ref={ref}
      className={cn(
        'flex h-[38px] w-full appearance-none rounded-md border border-input bg-card px-3 py-1 text-body shadow-sm',
        'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
        'disabled:cursor-not-allowed disabled:opacity-50',
        className
      )}
      {...props}
    >
      {children}
    </select>
  );
});

const Label = React.forwardRef(function Label({ className, children, ...props }, ref) {
  return (
    <label ref={ref} className={cn('flex flex-col gap-1 text-secondary text-[--text-secondary]', className)} {...props}>
      {children}
    </label>
  );
});

export { Input, Textarea, Select, Label };
