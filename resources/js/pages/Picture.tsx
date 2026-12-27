import { Head, useForm } from "@inertiajs/react";
import { Button } from "@janus-iam/ui/components/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@janus-iam/ui/components/card";
import { Input } from "@janus-iam/ui/components/input";
import { Label } from "@janus-iam/ui/components/label";
import { photoFullUrl } from "@janus-iam/ui/lib/urls";
import { useEffect, useState, type FormEvent } from "react";

import Layout from "@/components/layout";
import type { DomusUser } from "@/types";

interface PictureProps {
  user: DomusUser;
}

export default function Picture({ user }: PictureProps) {
  const { data, setData, patch, processing, errors } = useForm<{ image: File | null }>({
    image: null,
  });
  const [preview, setPreview] = useState(user.image ? photoFullUrl(user.image) : "");

  useEffect(() => {
    if (!data.image) return;
    const url = URL.createObjectURL(data.image);
    setPreview(url);
    return () => URL.revokeObjectURL(url);
  }, [data.image]);

  async function handleSelect(file: File | undefined) {
    if (!file) return;

    const source = await createImageBitmap(file);
    const side = Math.min(source.width, source.height);
    const canvas = document.createElement("canvas");
    canvas.width = 256;
    canvas.height = 256;
    const context = canvas.getContext("2d");
    if (!context) return;

    context.drawImage(
      source,
      (source.width - side) / 2,
      (source.height - side) / 2,
      side,
      side,
      0,
      0,
      256,
      256,
    );
    source.close();
    canvas.toBlob(
      (blob) => {
        if (blob) setData("image", new File([blob], "profile.jpg", { type: "image/jpeg" }));
      },
      "image/jpeg",
      0.9,
    );
  }

  function handleSave(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    patch("/profile", {
      forceFormData: true,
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
            Upload a square profile picture. It will be saved as a 256 × 256 JPEG.
          </p>
        </div>

        <Card>
          <CardContent className="flex flex-col items-start gap-4">
            <div className="bg-muted flex size-48 items-center justify-center overflow-hidden ring-1 ring-foreground/10">
              {preview ? (
                <img
                  src={preview}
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
            </dl>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Update picture</CardTitle>
            <CardDescription>
              Your new picture will also be saved to your Keycloak profile.
            </CardDescription>
          </CardHeader>
          <form onSubmit={handleSave}>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="image">Picture</Label>
                <Input
                  id="image"
                  name="image"
                  type="file"
                  accept="image/jpeg,image/png,image/gif"
                  onChange={(event) => void handleSelect(event.target.files?.[0])}
                />
                {errors.image ? <p className="text-destructive text-xs">{errors.image}</p> : null}
              </div>
            </CardContent>
            <CardFooter>
              <Button type="submit" disabled={processing || !data.image}>
                {processing ? "Saving…" : "Save picture"}
              </Button>
            </CardFooter>
          </form>
        </Card>
      </div>
    </Layout>
  );
}
