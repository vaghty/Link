import type { ComponentProps } from "react";
import { Slot } from "@radix-ui/react-slot";
import { cva, type VariantProps } from "class-variance-authority";
import { twMerge } from "tailwind-merge";
import { clsx } from "clsx";

// shadcn/ui Button adapted to the shared Persian touch and focus tokens.
const variants = cva("btn", {
  variants: {
    variant: {
      default: "primary",
      outline: "outline-action",
      destructive: "danger",
      ghost: "ghost",
    },
  },
  defaultVariants: { variant: "default" },
});
type Props = ComponentProps<"button"> &
  VariantProps<typeof variants> & { asChild?: boolean; busy?: boolean };
export function Button({
  variant,
  asChild = false,
  busy = false,
  className,
  type,
  disabled,
  ...rest
}: Props) {
  const Component = asChild ? Slot : "button";
  return (
    <Component
      data-slot="button"
      aria-busy={busy || undefined}
      type={asChild ? undefined : (type ?? "button")}
      disabled={busy || disabled}
      className={twMerge(clsx(variants({ variant }), className))}
      {...rest}
    />
  );
}
