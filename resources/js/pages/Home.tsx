import { Head, Link, usePage } from "@inertiajs/react";
import { Button } from "@janus-iam/ui/components/button";
import { Card, CardContent, CardHeader, CardTitle } from "@janus-iam/ui/components/card";
import { Marker, MarkerContent, MarkerIcon } from "@janus-iam/ui/components/marker";

import Layout from "@/components/layout";
import type { SharedPageProps } from "@/types";

interface HomeProps {
  health: {
    status: string;
    framework: string;
    version: string;
  };
}

export default function Home({ health }: HomeProps) {
  const connected = health.status === "connected";
  const { auth } = usePage<SharedPageProps>().props;

  return (
    <Layout navbar={false}>
      <Head title="Home" />
      <div className="container mx-auto max-w-3xl space-y-8 px-4 py-8">
        <h1 className="cn-font-heading text-5xl font-semibold tracking-tight text-balance">
          Domus
        </h1>
        <div className="grid gap-6">
          {!auth.user ? (
            <Card>
              <CardHeader>
                <CardTitle>Sign in to Domus</CardTitle>
              </CardHeader>
              <CardContent className="flex flex-wrap items-center gap-3">
                <Button
                  type="button"
                  onClick={() => window.location.assign("/auth/keycloak/redirect")}
                >
                  Sign in with Keycloak
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => window.location.assign("/auth/keycloak/register")}
                >
                  Create an account
                </Button>
              </CardContent>
            </Card>
          ) : (
            <Card>
              <CardHeader>
                <CardTitle>Signed in as {auth.user.name || "your account"}</CardTitle>
              </CardHeader>
              <CardContent>
                <Button nativeButton={false} render={<Link href="/dashboard" />}>
                  Open dashboard
                </Button>
              </CardContent>
            </Card>
          )}
          <Card>
            <CardHeader>
              <CardTitle>Server Status</CardTitle>
            </CardHeader>
            <CardContent>
              <Marker>
                <MarkerIcon>
                  <span
                    className={`block size-2 rounded-full ${connected ? "bg-green-500" : "bg-red-500"}`}
                  />
                </MarkerIcon>
                <MarkerContent>
                  {connected ? `Connected (${health.framework} ${health.version})` : "Disconnected"}
                </MarkerContent>
              </Marker>
            </CardContent>
          </Card>
        </div>
      </div>
    </Layout>
  );
}
