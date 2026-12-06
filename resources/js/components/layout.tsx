import { usePage } from "@inertiajs/react";
import { Toaster } from "@janus-iam/ui/components/sonner";
import { useEffect, type ReactNode } from "react";
import { toast } from "sonner";

import Header from "@/components/header";
import { ThemeProvider } from "@/components/theme-provider";
import type { SharedPageProps } from "@/types";

export default function Layout({ children }: { children: ReactNode }) {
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
      <div className="grid h-svh grid-rows-[auto_1fr]">
        <Header />
        <main className="overflow-y-auto">{children}</main>
      </div>
      <Toaster richColors />
    </ThemeProvider>
  );
}
