import { AlertTriangleIcon, CircleCheckIcon, InfoIcon, OctagonXIcon } from "lucide-react";
import type * as React from "react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { cn } from "@/lib/utils";

const styles = {
  info: { alert: "default", icon: InfoIcon },
  success: { alert: "success", icon: CircleCheckIcon },
  warning: { alert: "warning", icon: AlertTriangleIcon },
  error: { alert: "destructive", icon: OctagonXIcon },
} as const;

/** An alert with the icon of its variant; only errors interrupt screen readers. */
export function Message({
  variant = "info",
  title,
  children,
  className,
}: {
  variant?: keyof typeof styles;
  title?: React.ReactNode;
  children?: React.ReactNode;
  className?: string;
}) {
  const { alert, icon: Icon } = styles[variant];
  return (
    <Alert
      variant={alert}
      role={variant === "error" ? "alert" : "status"}
      className={cn("flex items-start *:[svg]:translate-y-0", className)}
    >
      <Icon className="size-8 shrink-0 rounded-full bg-current/15 p-2" />
      <div className="flex min-h-8 min-w-0 flex-1 flex-col justify-center gap-0.5">
        {title ? <AlertTitle>{title}</AlertTitle> : null}
        {children ? <AlertDescription>{children}</AlertDescription> : null}
      </div>
    </Alert>
  );
}
