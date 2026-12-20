import { Link, usePage } from "@inertiajs/react";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
} from "@janus-iam/ui/components/sidebar";
import {
  Fingerprint,
  Home,
  Image,
  LayoutDashboard,
  List,
  MonitorSmartphone,
  ShieldCheck,
} from "lucide-react";

import { ModeToggle } from "@/components/mode-toggle";
import UserMenu from "@/components/user-menu";
import type { SharedPageProps } from "@/types";

const LINKS = [
  { href: "/", label: "Home", icon: Home },
  { href: "/dashboard", label: "Dashboard", icon: LayoutDashboard },
  { href: "/account", label: "Account & security", icon: ShieldCheck },
  { href: "/events", label: "Events", icon: List },
  { href: "/signature", label: "Signature", icon: Fingerprint },
  { href: "/profile", label: "Picture", icon: Image },
  { href: "/sessions", label: "Sessions", icon: MonitorSmartphone },
] as const;

export default function AppSidebar() {
  const { url, props } = usePage<SharedPageProps>();
  const appName = typeof props.name === "string" && props.name ? props.name : "Janus Domus";

  return (
    <Sidebar collapsible="icon">
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              size="lg"
              render={<Link href="/" />}
              tooltip={appName}
              isActive={url === "/"}
            >
              <span className="cn-font-heading flex size-8 items-center justify-center rounded-md bg-sidebar-primary text-xs font-semibold text-sidebar-primary-foreground">
                J
              </span>
              <span className="truncate font-medium">{appName}</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel>Navigation</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {LINKS.map(({ href, label, icon: Icon }) => {
                if (href === "/account" && !props.auth?.user) return null;
                const isActive =
                  href === "/" ? url === "/" : url === href || url.startsWith(`${href}/`);

                return (
                  <SidebarMenuItem key={href}>
                    <SidebarMenuButton
                      isActive={isActive}
                      tooltip={label}
                      render={<Link href={href} />}
                    >
                      <Icon />
                      <span>{label}</span>
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                );
              })}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter>
        <div className="flex items-center gap-2 group-data-[collapsible=icon]:flex-col">
          <ModeToggle />
          <div className="min-w-0 flex-1 group-data-[collapsible=icon]:w-full">
            <UserMenu />
          </div>
        </div>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  );
}
