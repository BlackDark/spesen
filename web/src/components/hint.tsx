import type * as React from "react";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

/** Explains its child on hover. Touch and screen readers do not get it, so the opened item must say the same. */
export function Hint({ text, children }: { text: React.ReactNode; children: React.ReactElement }) {
  return (
    <Tooltip disableHoverablePopup>
      <TooltipTrigger render={children} />
      <TooltipContent>{text}</TooltipContent>
    </Tooltip>
  );
}
