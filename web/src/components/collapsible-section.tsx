import { ChevronDownIcon } from "lucide-react";
import type * as React from "react";
import { useState } from "react";
import { flushSync } from "react-dom";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import { cn } from "@/lib/utils";

const styles = {
  card: { root: "rounded-xl bg-card", trigger: "px-4 py-3 sm:px-5", content: "px-4 py-4 sm:px-5" },
  inset: { root: "rounded-lg", trigger: "px-3 py-2.5", content: "p-3" },
} as const;

/**
 * A bordered section that starts closed. It follows `expanded` when that changes.
 * The content stays mounted so that the browser still validates its required fields.
 */
export function CollapsibleSection({
  title,
  detail,
  variant = "inset",
  expanded = false,
  className,
  children,
}: {
  title: React.ReactNode;
  detail?: React.ReactNode;
  variant?: keyof typeof styles;
  expanded?: boolean;
  className?: string;
  children: React.ReactNode;
}) {
  const [open, setOpen] = useState(expanded);
  const [lastExpanded, setLastExpanded] = useState(expanded);
  if (lastExpanded !== expanded) {
    setLastExpanded(expanded);
    setOpen(expanded);
  }
  const style = styles[variant];
  return (
    <Collapsible open={open} onOpenChange={setOpen} className={cn("border", style.root)}>
      <CollapsibleTrigger
        className={cn(
          "group flex w-full items-center justify-between gap-2 rounded-[inherit] text-left text-sm font-medium outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
          style.trigger,
        )}
      >
        {title}
        <span className="flex items-center gap-2 text-xs font-normal text-muted-foreground">
          {detail}
          <ChevronDownIcon className="size-4 transition-transform group-data-panel-open:rotate-180" />
        </span>
      </CollapsibleTrigger>
      <CollapsibleContent
        keepMounted
        // The browser can only focus and explain an invalid field that is visible.
        onInvalidCapture={() => flushSync(() => setOpen(true))}
        className={cn("border-t", style.content, className)}
      >
        {children}
      </CollapsibleContent>
    </Collapsible>
  );
}
