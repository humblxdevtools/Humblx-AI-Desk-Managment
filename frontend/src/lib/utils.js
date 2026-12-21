import { clsx } from 'clsx';
import { extendTailwindMerge } from 'tailwind-merge';

// shadcn/ui convention: `@/lib/utils` exports cn. tailwind-merge is extended with the custom font-size
// names from tailwind.config.js so `text-caption`/`text-body` never collide with text colour utilities.
const twMerge = extendTailwindMerge({
  extend: {
    classGroups: {
      'font-size': [{ text: ['body', 'h1', 'h2', 'h3', 'caption', 'table'] }]
    }
  }
});

export function cn(...inputs) {
  return twMerge(clsx(inputs));
}
