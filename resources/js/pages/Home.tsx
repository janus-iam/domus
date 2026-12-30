import { Head, Link, usePage } from "@inertiajs/react";
import { Button } from "@janus-iam/ui/components/button";
import { Card, CardContent, CardHeader, CardTitle } from "@janus-iam/ui/components/card";

import Layout from "@/components/layout";
import type { SharedPageProps } from "@/types";

export default function Home() {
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
        </div>
      </div>
    </Layout>
  );
}
