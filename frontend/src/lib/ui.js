import { cva } from 'class-variance-authority';
import { clsx } from 'clsx';
import { extendTailwindMerge } from 'tailwind-merge';

// tailwind-merge does not know the custom fontSize names from tailwind.config.js, so it treats
// `text-caption` (and friends) as a text colour and drops `text-white` from buttons. Registering
// the scale keeps `text-<colour>` and `text-<size>` in separate class groups.
const twMerge = extendTailwindMerge({
  extend: {
    classGroups: {
      'font-size': [{ text: ['body', 'h1', 'h2', 'h3', 'caption', 'table'] }]
    }
  }
});

// cn is the shadcn helper: merge conditional classes with Tailwind-aware conflict resolution.
export function cn(...inputs) {
  return twMerge(clsx(inputs));
}

// Button variants follow the New York neutral set the design system names, with the measured heights.
export const buttonVariants = cva(
  'inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-md text-body font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50',
  {
    variants: {
      variant: {
        default: 'bg-primary text-primary-foreground hover:bg-[#353530]',
        secondary: 'border border-border bg-card text-foreground hover:bg-accent',
        outline: 'border border-border bg-transparent hover:bg-accent',
        ghost: 'hover:bg-accent hover:text-accent-foreground',
        destructive: 'bg-destructive text-destructive-foreground hover:bg-[#9e3030]',
        // The reference workspace uses the dark desk green for the request card action.
        success: 'bg-[#1f4d3f] text-white hover:bg-[#17392e]',
        // Caller actions use the measured green rather than the staff black.
        caller: 'bg-caller-accent text-white hover:bg-caller-accentHover'
      },
      size: {
        default: 'h-9 px-4', // ~36px, the measured staff button height
        sm: 'h-8 px-3 text-caption',
        lg: 'h-11 px-5', // caller touch target, close to the measured 44-46px
        icon: 'h-9 w-9'
      }
    },
    defaultVariants: { variant: 'default', size: 'default' }
  }
);

export const badgeVariants = cva(
  'inline-flex items-center rounded-full border px-2.5 py-0.5 text-caption font-semibold transition-colors',
  {
    variants: {
      variant: {
        default: 'border-transparent bg-primary text-primary-foreground',
        secondary: 'border-border bg-secondary text-secondary-foreground',
        outline: 'text-foreground',
        synthetic: 'border-[#1d4ed8] text-[#1d4ed8]',
        routine: 'border-[#e5e9ec] bg-[#f2f4f5] text-[#6b7479]',
        pending: 'border-[#f1d99c] bg-[#fff4d9] text-[#805811]',
        active: 'border-[#cadafb] bg-[#eaf1ff] text-[#234f9b]',
        completed: 'border-[#c4e4ce] bg-[#e7f4eb] text-[#1d6b3d]',
        alert: 'border-[#f1c8c1] bg-[#fff0ed] text-[#a12e20]',
        hold: 'border-[#dbd5fb] bg-[#f0edff] text-[#5b4c91]'
      }
    },
    defaultVariants: { variant: 'secondary' }
  }
);

export const cardVariants = cva('rounded-lg border border-border bg-card text-card-foreground shadow-sm');

export const surfaceVariants = cva('rounded-lg border border-border bg-card p-6 shadow-sm');

// statusBadgeVariant maps a product status to the measured semantic family, so colour always has a name.
export function statusBadgeVariant(status) {
  switch ((status || '').toUpperCase()) {
    case 'COMPLETED':
    case 'CLOSED':
    case 'RESOLVED':
      return 'completed';
    case 'PENDING_APPROVAL':
    case 'NEEDS_CLARIFICATION':
    case 'NEEDS_REVIEW':
    case 'UNASSIGNED':
      return 'pending';
    case 'IN_PROGRESS':
    case 'ASSIGNED':
    case 'ACKNOWLEDGED':
    case 'REOPENED':
      return 'active';
    case 'ON_HOLD':
      return 'hold';
    case 'CANCELLED':
    case 'URGENT':
    case 'POSSIBLE_HAZARD':
      return 'alert';
    case 'ROUTINE':
      return 'routine';
    default:
      return 'outline';
  }
}
