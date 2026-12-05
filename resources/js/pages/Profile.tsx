import { Head, useForm } from "@inertiajs/react";
import { Button } from "@janus-iam/ui/components/button";
import { Input } from "@janus-iam/ui/components/input";
import { Label } from "@janus-iam/ui/components/label";
import type { FormEvent } from "react";

import Layout from "@/components/layout";
import type { DomusUser } from "@/types";

interface ProfileProps {
  user: DomusUser;
}

export default function Profile({ user }: ProfileProps) {
  const { data, setData, patch, processing, errors } = useForm({
    image: user.image ?? "",
  });

  function handleSave(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    patch("/profile", {
      preserveScroll: true,
    });
  }

  return (
    <Layout>
      <Head title="Profile" />
      <div className="container mx-auto max-w-3xl space-y-8 px-4 py-6">
        <div>
          <h1 className="text-2xl font-semibold">Profile</h1>
          <p className="text-muted-foreground text-sm">
            Your profile picture is stored on the user record (synced from the Keycloak{" "}
            <code className="text-xs">picture</code> attribute on sign-in).
          </p>
        </div>

        <section className="flex flex-col items-start gap-4">
          <div className="bg-muted flex size-48 items-center justify-center overflow-hidden rounded-lg border">
            {user.image ? (
              <img
                src={user.image}
                alt={`${user.name}'s profile picture`}
                className="size-full object-cover"
              />
            ) : (
              <span className="text-muted-foreground text-sm">No picture set</span>
            )}
          </div>
          <dl className="space-y-1 text-sm">
            <div className="flex gap-2">
              <dt className="text-muted-foreground">Name</dt>
              <dd>{user.name}</dd>
            </div>
            <div className="flex gap-2">
              <dt className="text-muted-foreground">Email</dt>
              <dd>{user.email}</dd>
            </div>
            {user.plain_email ? (
              <div className="flex gap-2">
                <dt className="text-muted-foreground">Plain Email</dt>
                <dd>{user.plain_email}</dd>
              </div>
            ) : null}
            {user.image ? (
              <div className="flex flex-col gap-1">
                <dt className="text-muted-foreground">Image URL</dt>
                <dd className="text-muted-foreground font-mono text-xs break-all">{user.image}</dd>
              </div>
            ) : null}
          </dl>
        </section>

        <section className="space-y-4 border-t pt-6">
          <div>
            <h2 className="font-medium">Update picture</h2>
            <p className="text-muted-foreground text-sm">
              Paste an image URL to update the local user attribute, or clear the field to remove
              it.
            </p>
          </div>

          <form onSubmit={handleSave} className="max-w-lg space-y-4">
            <div className="space-y-2">
              <Label htmlFor="image">Image URL</Label>
              <Input
                id="image"
                name="image"
                type="url"
                placeholder="https://example.com/avatar.png"
                value={data.image}
                onChange={(event) => setData("image", event.target.value)}
              />
              {errors.image ? <p className="text-destructive text-xs">{errors.image}</p> : null}
            </div>
            <Button type="submit" disabled={processing}>
              {processing ? "Saving…" : "Save picture"}
            </Button>
          </form>
        </section>
      </div>
    </Layout>
  );
}
