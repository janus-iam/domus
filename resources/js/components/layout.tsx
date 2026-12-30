import { usePage } from "@inertiajs/react";
import { SidebarInset, SidebarProvider, SidebarTrigger } from "@janus-iam/ui/components/sidebar";
import { TooltipProvider } from "@janus-iam/ui/components/tooltip";
import { Toaster } from "@janus-iam/ui/components/sonner";
import { useEffect, type ReactNode } from "react";
import { toast } from "sonner";

import AppSidebar from "@/components/app-sidebar";
import { ThemeProvider } from "@/components/theme-provider";
import type { SharedPageProps } from "@/types";

interface LayoutProps {
  children: ReactNode;
  navbar?: boolean;
}

export default function Layout({ children, navbar = true }: LayoutProps) {
  const { status, error } = usePage<SharedPageProps>().props;

  useEffect(() => {
    if (status) {
      toast.success(status);
    }
  }, [status]);

  useEffect(() => {
    if (typeof error === "string" && error) {
      toast.error(error);
    }
  }, [error]);

  return (
    <ThemeProvider
      attribute="class"
      defaultTheme="dark"
      disableTransitionOnChange
      storageKey="vite-ui-theme"
    >
      <TooltipProvider>
        <SidebarProvider>
          {navbar && <AppSidebar />}
          <SidebarInset className="overflow-hidden">
            {navbar && (
              <header className="flex h-12 shrink-0 items-center gap-2 border-b border-sidebar-border px-3 md:hidden">
                <SidebarTrigger />
                <span className="cn-font-heading text-sm font-medium">Janus Domus</span>
              </header>
            )}
            <div className="min-h-0 flex-1 overflow-y-auto">{children}</div>
          </SidebarInset>
        </SidebarProvider>
      </TooltipProvider>
      <Toaster richColors />
    </ThemeProvider>
  );
}
