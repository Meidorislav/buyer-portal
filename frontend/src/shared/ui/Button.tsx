import type { ComponentProps } from 'react'
import { Slot } from '@radix-ui/react-slot'
import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from '../lib/utils'

const buttonVariants = cva(
  'inline-flex shrink-0 items-center justify-center gap-2 rounded-full font-medium transition hover:bg-hover active:scale-95 disabled:pointer-events-none disabled:opacity-60',
  {
    variants: {
      variant: {
        glass: 'glass-control',
        ghost: 'text-muted hover:text-ink',
      },
      size: {
        default: 'min-h-11 sm:min-h-9 px-3 text-sm',
        icon: 'size-11 sm:size-9',
      },
    },
    defaultVariants: { variant: 'glass', size: 'default' },
  },
)

type ButtonProps = ComponentProps<'button'> & VariantProps<typeof buttonVariants> & {
  asChild?: boolean
}

export function Button({ className, variant, size, asChild, ...props }: ButtonProps) {
  const Component = asChild ? Slot : 'button'
  return <Component className={cn(buttonVariants({ variant, size }), className)} {...props} />
}
