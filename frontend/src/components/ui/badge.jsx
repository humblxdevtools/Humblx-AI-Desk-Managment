import * as React from "react"
import { badgeVariants, surfaceVariants } from "@/lib/ui"
import { cn } from "@/lib/utils"

// shadcn/ui Badge (new-york style, JSX) plus the shared Surface wrapper the staff screens compose.
function Badge({ className, variant, ...props }) {
  return (
    <span className={cn(badgeVariants({ variant }), className)} {...props} />
  )
}

const Surface = React.forwardRef(({ className, ...props }, ref) => (
  <section ref={ref} className={cn(surfaceVariants(), "flex flex-col gap-3", className)} {...props} />
))
Surface.displayName = "Surface"

export { Badge, badgeVariants, Surface }
