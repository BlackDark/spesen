import { AlertTriangleIcon, InfoIcon, OctagonXIcon } from "lucide-react";
import type * as React from "react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";

const styles = {
  info: { alert: "default", icon: InfoIcon },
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
    <Alert variant={alert} role={variant === "error" ? "alert" : "status"} className={className}>
      <Icon />
      {title ? <AlertTitle>{title}</AlertTitle> : null}
      {children ? <AlertDescription>{children}</AlertDescription> : null}
    </Alert>
  );
}
