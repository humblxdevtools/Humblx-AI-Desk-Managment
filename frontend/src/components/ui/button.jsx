import * as React from 'react';
import { Slot } from '@radix-ui/react-slot';
import { buttonVariants, cn } from '../../lib/ui.js';

// shadcn-style Button on the New York neutral variant set, with the measured staff/caller sizes.
const Button = React.forwardRef(function Button({ className, variant, size, asChild = false, ...props }, ref) {
  const Component = asChild ? Slot : 'button';
  return <Component className={cn(buttonVariants({ variant, size }), className)} ref={ref} {...props} />;
});

export { Button };
