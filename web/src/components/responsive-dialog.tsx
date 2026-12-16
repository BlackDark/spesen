import type * as React from "react";
import { useRef } from "react";
import { DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { cn } from "@/lib/utils";

/**
 * Bottom sheet on phones, centred dialog from sm upwards. Mark the field to
 * focus first with data-initial-focus; autoFocus would run before the dialog
 * records which element gets focus back on close.
 */
export function ResponsiveDialogContent({
  title,
  description,
  children,
  wide,
}: {
  title: React.ReactNode;
  description?: React.ReactNode;
  children: React.ReactNode;
  wide?: boolean;
}) {
  const popup = useRef<HTMLDivElement>(null);
  return (
    <DialogContent
      ref={popup}
      initialFocus={() => popup.current?.querySelector<HTMLElement>("[data-initial-focus]") ?? true}
      className={cn(
        "flex max-h-[92dvh] max-w-none flex-col gap-0 overflow-hidden p-0",
        "top-auto bottom-0 left-0 translate-x-0 translate-y-0 rounded-b-none",
        "sm:top-1/2 sm:bottom-auto sm:left-1/2 sm:w-[calc(100vw-2rem)] sm:-translate-x-1/2 sm:-translate-y-1/2 sm:rounded-b-xl",
        wide ? "sm:max-w-3xl" : "sm:max-w-lg",
      )}
    >
      <DialogHeader className="border-b py-4 pr-14 pl-5">
        <DialogTitle>{title}</DialogTitle>
        {description ? <DialogDescription>{description}</DialogDescription> : null}
      </DialogHeader>
      <div className="overflow-y-auto px-5 py-4 pb-[max(1rem,env(safe-area-inset-bottom))]">{children}</div>
    </DialogContent>
  );
}
