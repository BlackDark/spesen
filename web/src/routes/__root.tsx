import type { QueryClient } from "@tanstack/react-query";
import { createRootRouteWithContext, Outlet } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { errorText } from "@/lib/api";
import { m } from "@/paraglide/messages";

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  component: Root,
  errorComponent: ({ error, reset }) => (
    <div className="mx-auto grid max-w-md gap-3 p-10 text-center">
      <p className="font-medium">{m.err_unknown()}</p>
      <p className="text-sm text-muted-foreground">{errorText(error)}</p>
      <Button variant="link" onClick={reset}>
        {m.retry()}
      </Button>
    </div>
  ),
  notFoundComponent: () => (
    <div className="mx-auto max-w-md p-10 text-center text-muted-foreground">{m.not_found()}</div>
  ),
});

const HINT_DELAY_MS = 400;

function Root() {
  return (
    <TooltipProvider delay={HINT_DELAY_MS}>
      <Outlet />
      <Toaster position="top-center" richColors closeButton />
    </TooltipProvider>
  );
}
