import { router, usePage } from "@inertiajs/react";
import { Button } from "@janus-iam/ui/components/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@janus-iam/ui/components/dropdown-menu";

import type { SharedPageProps } from "@/types";

export default function UserMenu() {
  const { auth } = usePage<SharedPageProps>().props;
  const user = auth?.user ?? null;

  if (!user) {
    return (
      <Button
        type="button"
        variant="outline"
        onClick={() => {
          window.location.assign("/auth/keycloak/redirect");
        }}
      >
        Sign in with Janus
      </Button>
    );
  }

  const displayName = user.name || "Account";

  return (
    <DropdownMenu>
      <DropdownMenuTrigger render={<Button variant="outline" />}>
        {displayName}
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="bg-card min-w-48">
        <DropdownMenuGroup>
          <DropdownMenuLabel className="font-normal">
            <div className="flex flex-col gap-0.5">
              <span className="font-medium">{displayName}</span>
              <span className="text-muted-foreground text-xs">{user.email || "No email"}</span>
            </div>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem
            variant="destructive"
            onClick={() => {
              router.post("/logout");
            }}
          >
            Sign out
          </DropdownMenuItem>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
