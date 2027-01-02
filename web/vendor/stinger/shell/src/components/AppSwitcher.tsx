import { useLocation, useNavigate } from "react-router-dom";
import { Check, ChevronsUpDown } from "lucide-react";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@stinger/ui/dropdown-menu";
import { cn } from "@stinger/ui/lib/utils";
import { isNavActive, useShellConfig } from "@stinger/shell/lib/shell-config";

/**
 * The brand as a menu of the product's apps (`ShellConfig.apps`).
 *
 * `variant`: `full` is the logo and the name, `logo` the logo alone (the
 * collapsed sidebar), `name` the name alone (the top bar on a phone).
 */
export function AppSwitcher({
  variant = "full",
  onNavigate,
}: {
  variant?: "full" | "logo" | "name";
  onNavigate?: () => void;
}) {
  const { brand, apps } = useShellConfig();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const BrandMark = brand.icon;
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={(triggerProps) => (
          <button
            {...triggerProps}
            type="button"
            aria-label={`${brand.label}: switch app`}
            title={variant === "logo" ? "Switch app" : undefined}
            className={cn(
              "flex min-w-0 items-center gap-1.5 rounded-xl text-sm font-semibold outline-none hover:bg-sidebar-accent focus-visible:ring-1 focus-visible:ring-sidebar-ring",
              variant === "full" && "pr-1.5",
              variant === "name" && "h-8 px-2",
            )}
          />
        )}
      >
        {variant !== "name" && (
          <span className="flex size-8 shrink-0 items-center justify-center rounded-xl bg-sidebar-primary text-sidebar-primary-foreground">
            <BrandMark className="size-4" />
          </span>
        )}
        {variant !== "logo" && (
          <>
            <span className="truncate">{brand.label}</span>
            <ChevronsUpDown className="size-3.5 shrink-0 text-muted-foreground" />
          </>
        )}
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" sideOffset={6} className="w-52">
        {apps.map(({ label, icon: Icon, to }) => {
          const current = isNavActive(pathname, to);
          return (
            <DropdownMenuItem
              key={to}
              aria-current={current ? "true" : undefined}
              className="gap-2.5"
              onSelect={() => {
                onNavigate?.();
                navigate(to);
              }}
            >
              {Icon ? <Icon /> : null}
              <span className="flex-1">{label}</span>
              {current && <Check className="text-muted-foreground" />}
            </DropdownMenuItem>
          );
        })}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
