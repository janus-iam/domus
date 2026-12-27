import { Head, Link } from "@inertiajs/react";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@janus-iam/ui/components/card";
import { Empty, EmptyDescription, EmptyHeader } from "@janus-iam/ui/components/empty";
import { identiconFullUrl } from "@janus-iam/ui/lib/urls";

import Layout from "@/components/layout";

const LEARN_MORE_URL = "https://getjanus.eu/blog/security-signature-and-passkeys";

interface SignatureProps {
  hash: string | null;
}

export default function Signature({ hash }: SignatureProps) {
  const signatureUrl = hash ? identiconFullUrl(hash) : null;
  const unexpectedSignatureUrl = identiconFullUrl("pistache");
  return (
    <Layout>
      <Head title="Security Signature" />
      <div className="container mx-auto max-w-3xl space-y-6 px-4 py-6">
        <div>
          <h1 className="text-2xl font-semibold">Security Signature</h1>
          <p className="text-muted-foreground text-sm">
            Your personal identicon — a visual check that you are on genuine Janus.{" "}
            <a
              href={LEARN_MORE_URL}
              target="_blank"
              rel="noopener noreferrer"
              className="text-foreground underline underline-offset-4"
            >
              Learn more about Security Signature and passkeys
            </a>
          </p>
        </div>

        <Card className="border-amber-500/50 bg-amber-500/5">
          <CardHeader>
            <CardTitle>Security warning</CardTitle>
            <CardDescription>
              If you see an identicon like this one where your own signature should appear on a
              Janus page, stop and contact us.
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-wrap items-center gap-4">
            <img
              src={unexpectedSignatureUrl}
              alt="Example unexpected security signature identicon"
              className="size-20 bg-background ring-1 ring-foreground/10"
            />
            <Link
              href="/contact/signature"
              className="text-sm font-medium text-foreground underline underline-offset-4"
            >
              Contact us
            </Link>
          </CardContent>
        </Card>

        {!hash ? (
          <Empty className="border border-dashed">
            <EmptyHeader>
              <EmptyDescription>
                No security signature hash is available for this account yet.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : null}

        {signatureUrl ? (
          <Card>
            <CardContent className="flex flex-col items-start gap-4">
              <img
                src={signatureUrl}
                alt="Your Janus Security Signature identicon"
                className="bg-background size-48 ring-1 ring-foreground/10"
              />
              <p className="text-muted-foreground font-mono text-xs break-all">
                Also available at:{" "}
                <a
                  href={signatureUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-foreground underline underline-offset-4"
                >
                  {signatureUrl}
                </a>
              </p>
            </CardContent>
          </Card>
        ) : null}
      </div>
    </Layout>
  );
}
