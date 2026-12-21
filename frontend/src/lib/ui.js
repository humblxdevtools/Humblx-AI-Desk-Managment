import { cva } from 'class-variance-authority';
import { cn } from './utils.js';

// cn lives in lib/utils.js (shadcn/ui convention) and is re-exported here for existing imports.
export { cn };

// shadcn/ui New York button variants with Vercel/Geist proportions and the ElevenLabs palette.
export const buttonVariants = cva(
  'inline-flex select-none items-center justify-center gap-1.5 whitespace-nowrap rounded-md text-body font-medium transition-[color,background-color,border-color,box-shadow] duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0',
  {
    variants: {
      variant: {
        default: 'bg-primary text-primary-foreground shadow-xs hover:bg-primary/90',
        secondary: 'border border-border bg-card text-foreground shadow-xs hover:bg-accent hover:text-accent-foreground',
        outline: 'border border-border bg-transparent hover:bg-accent hover:text-accent-foreground',
        ghost: 'text-foreground hover:bg-accent hover:text-accent-foreground',
        destructive: 'bg-destructive text-destructive-foreground shadow-xs hover:bg-destructive/90',
        // The reference workspace uses the dark desk green for the request card action.
        success: 'bg-[#1f4d3f] text-white shadow-xs hover:bg-[#17392e]',
        // Caller actions keep the green highlight the product uses to open patient/bystander surfaces.
        caller: 'bg-caller-accent text-white shadow-xs hover:bg-caller-accentHover'
      },
      size: {
        default: 'h-9 px-3.5 py-2',
        sm: 'h-8 px-3 text-caption',
        lg: 'h-10 px-5',
        icon: 'h-9 w-9 p-0'
      }
    },
    defaultVariants: { variant: 'default', size: 'default' }
  }
);

export const badgeVariants = cva(
  'inline-flex items-center gap-1 whitespace-nowrap rounded-full border px-2 py-0.5 text-[11px] font-medium leading-[16px] tracking-[0.01em] transition-colors',
  {
    variants: {
      variant: {
        default: 'border-transparent bg-primary text-primary-foreground',
        secondary: 'border-border bg-secondary text-secondary-foreground',
        outline: 'text-foreground',
        synthetic: 'border-[#bfdbfe] bg-[#eff6ff] text-[#1d4ed8]',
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

export const surfaceVariants = cva('rounded-lg border border-border bg-card p-5 shadow-sm');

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
