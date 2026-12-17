import * as React from 'react';
import { badgeVariants, cardVariants, cn, surfaceVariants } from '../../lib/ui.js';

// shadcn-style Badge, Card and the shared surface used by staff screens.
const Badge = React.forwardRef(function Badge({ className, variant, ...props }, ref) {
  return <span className={cn(badgeVariants({ variant }), className)} ref={ref} {...props} />;
});

const Card = React.forwardRef(function Card({ className, ...props }, ref) {
  return <div className={cn(cardVariants(), className)} ref={ref} {...props} />;
});

const Surface = React.forwardRef(function Surface({ className, ...props }, ref) {
  return <section className={cn(surfaceVariants(), 'flex flex-col gap-3', className)} ref={ref} {...props} />;
});

export { Badge, Card, Surface };
