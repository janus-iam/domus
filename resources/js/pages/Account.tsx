import { Head, router, useForm, usePage } from "@inertiajs/react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@janus-iam/ui/components/alert-dialog";
import { Badge } from "@janus-iam/ui/components/badge";
import { Button } from "@janus-iam/ui/components/button";
import { Card, CardContent, CardHeader } from "@janus-iam/ui/components/card";
import { Checkbox } from "@janus-iam/ui/components/checkbox";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@janus-iam/ui/components/dialog";
import { Input } from "@janus-iam/ui/components/input";
import { Label } from "@janus-iam/ui/components/label";
import { ArrowUpRight, CircleAlert, Info, ShieldCheck, UserRound } from "lucide-react";
import { useState } from "react";

import Layout from "@/components/layout";

const groups = [
  {
    title: "Sign-in methods",
    icon: ShieldCheck,
    actions: [
      ["UPDATE_PASSWORD", "Password", "Choose a new password in Keycloak.", "Change password"],
      ["CONFIGURE_TOTP", "Authenticator app", "Set up one-time codes on your phone.", "Set up app"],
      [
        "CONFIGURE_RECOVERY_AUTHN_CODES",
        "Recovery codes",
        "Generating new codes replaces the old ones.",
        "Generate codes",
      ],
      [
        "webauthn-register",
        "Security key",
        "Add a second factor with WebAuthn.",
        "Add security key",
      ],
      [
        "webauthn-register-passwordless",
        "Passkey",
        "Use WebAuthn to sign in without a password.",
        "Add passkey",
      ],
    ],
  },
  {
    title: "Profile & preferences",
    icon: UserRound,
    actions: [
      ["UPDATE_PROFILE", "Name", "Edit your first and last name.", "Edit name"],
      ["VERIFY_PROFILE", "Profile verification", "", "Verify profile"],
      [
        "UPDATE_EMAIL",
        "Email address",
        "Change the real mailbox stored for your Janus account.",
        "Change email",
      ],
      [
        "VERIFY_EMAIL",
        "Email verification",
        "Verify the email address on your Keycloak account.",
        "Verify email",
      ],
      ["update_user_locale", "Language", "", "Change language"],
      ["TERMS_AND_CONDITIONS", "Terms and conditions", "", "Review terms"],
    ],
  },
  {
    title: "Remove access",
    icon: CircleAlert,
    actions: [
      [
        "delete_credential",
        "Saved credential",
        "Make sure you have another way to sign in.",
        "Delete credential",
      ],
      [
        "delete_account",
        "Janus account",
        "Permanently delete your account and lose access to connected apps.",
        "Delete account",
      ],
    ],
  },
] as const;

type Action = (typeof groups)[number]["actions"][number][0];

interface AccountProps {
  disabledReasons: Record<Action, string>;
  credentials: { id: string; type: string; label: string }[];
  plainEmail: string;
  signInStatus: Partial<Record<Action, string>> | null;
}

export default function Account({
  disabledReasons,
  credentials,
  plainEmail,
  signInStatus,
}: AccountProps) {
  const { accountNotice } = usePage().flash;
  const [pending, setPending] = useState<Action | null>(null);
  const [skip, setSkip] = useState<Partial<Record<Action, boolean>>>({});
  const [credentialId, setCredentialId] = useState("");
  const [askingToDelete, setAskingToDelete] = useState(false);
  const [askingToDeleteCredential, setAskingToDeleteCredential] = useState(false);
  const [answer, setAnswer] = useState("");
  const [editingEmail, setEditingEmail] = useState(false);
  const emailForm = useForm({ email: plainEmail });
  const selected = credentials.find((item) => item.id === credentialId);
  const answered = answer.trim() === "12";

  function start(action: Action, confirmed = false) {
    const deleting = action === "delete_account" || action === "delete_credential";
    if (action === "UPDATE_EMAIL") {
      emailForm.setData("email", plainEmail);
      emailForm.clearErrors();
      setEditingEmail(true);
      return;
    }
    if (action === "delete_credential" && !confirmed) {
      setAskingToDeleteCredential(true);
      return;
    }
    if (action === "delete_account" && !confirmed) {
      setAskingToDelete(true);
      setAnswer("");
      return;
    }
    if (action === "delete_account" && !answered) {
      return;
    }
    setPending(action);
    router.post(
      "/account/actions",
      {
        action,
        confirmed: deleting,
        credentialId: action === "delete_credential" ? credentialId : "",
        skipIfExists: skip[action] ?? false,
        answer: action === "delete_account" ? answer.trim() : "",
      },
      {
        onFinish: () => {
          setPending(null);
          setAskingToDelete(false);
          setAskingToDeleteCredential(false);
          setAnswer("");
        },
      },
    );
  }

  return (
    <Layout>
      <Head title="Account & security" />
      <div className="mx-auto max-w-5xl space-y-6 px-4 py-6 sm:px-6 sm:py-8">
        <div className="space-y-1">
          <h1 className="cn-font-heading text-2xl font-semibold tracking-tight">
            Account & security
          </h1>
          <p className="text-muted-foreground text-sm">
            Changes happen in Keycloak. You may be asked to sign in again.
          </p>
        </div>
        {typeof accountNotice === "string" && (
          <p
            role="status"
            className="bg-muted flex items-start gap-2 rounded-lg border p-3 text-sm"
          >
            <Info className="mt-0.5 size-4 shrink-0" />
            {accountNotice}
          </p>
        )}
        <div className="grid gap-5 xl:grid-cols-2">
          {groups.map(({ title, icon: Icon, actions }) => (
            <Card key={title} className="min-w-0 gap-0 pb-0 last:col-span-full">
              <CardHeader className="border-b">
                <h2 className="flex items-center gap-2 text-base font-semibold">
                  <Icon className="size-5" />
                  {title}
                </h2>
              </CardHeader>
              <CardContent className="divide-y">
                {actions.map(([action, name, description, label]) => {
                  const reason = disabledReasons[action];
                  const destructive = action === "delete_account" || action === "delete_credential";
                  const enabled = reason === "" && (action !== "delete_credential" || selected);
                  return (
                    <div
                      key={action}
                      className="flex flex-col gap-3 py-4 sm:flex-row sm:items-center sm:justify-between"
                    >
                      <div className="min-w-0 space-y-1">
                        <h3 className="text-sm font-medium">{name}</h3>
                        {signInStatus?.[action] ? (
                          <Badge variant="outline">{signInStatus[action]}</Badge>
                        ) : null}
                        <p
                          id={`${action}-description`}
                          className="text-muted-foreground text-pretty"
                        >
                          {reason || description}
                          {action === "UPDATE_EMAIL" && !reason && plainEmail
                            ? ` Current address: ${plainEmail}.`
                            : ""}
                        </p>
                        {!reason &&
                          (action === "webauthn-register" ||
                            action === "webauthn-register-passwordless") && (
                            <label className="mt-2 flex min-h-8 cursor-pointer items-center gap-2 sm:min-h-6">
                              <Checkbox
                                className="size-5 sm:size-4"
                                aria-label={`Skip if ${name.toLowerCase()} already exists`}
                                checked={skip[action] ?? false}
                                onCheckedChange={(checked) =>
                                  setSkip({ ...skip, [action]: checked })
                                }
                              />
                              Skip if already registered
                            </label>
                          )}
                        {action === "delete_credential" && !reason && (
                          <select
                            aria-label="Credential to delete"
                            className="bg-background mt-2 h-8 w-full max-w-xs rounded-md border px-2"
                            value={credentialId}
                            onChange={(event) => setCredentialId(event.target.value)}
                          >
                            <option value="">Choose a credential</option>
                            {credentials.map(({ id, label, type }) => (
                              <option key={id} value={id}>
                                {label ? `${label} · ` : ""}
                                {type} · {id.slice(-8)}
                              </option>
                            ))}
                          </select>
                        )}
                      </div>
                      <Button
                        type="button"
                        className="disabled:opacity-75"
                        aria-describedby={`${action}-description`}
                        variant={destructive ? "destructive" : "outline"}
                        disabled={!enabled || pending !== null}
                        onClick={() => start(action)}
                      >
                        {pending === action ? "Opening Keycloak…" : label}
                        {action !== "UPDATE_EMAIL" && !destructive && !reason && <ArrowUpRight />}
                      </Button>
                    </div>
                  );
                })}
              </CardContent>
            </Card>
          ))}
        </div>
      </div>
      <Dialog
        open={editingEmail}
        onOpenChange={(open) => {
          if (!emailForm.processing) setEditingEmail(open);
        }}
      >
        <DialogContent className="sm:max-w-md">
          <form
            className="grid gap-4"
            onSubmit={(event) => {
              event.preventDefault();
              emailForm.post("/account/email", {
                preserveScroll: true,
                onSuccess: () => setEditingEmail(false),
              });
            }}
          >
            <DialogHeader>
              <DialogTitle>Change email address</DialogTitle>
              <DialogDescription>
                This updates the real mailbox for your Janus account. Keycloak keeps a separate
                proxy address for sign-in.
              </DialogDescription>
            </DialogHeader>
            <div className="space-y-2">
              <Label htmlFor="plain-email">Email address</Label>
              <Input
                id="plain-email"
                type="email"
                autoComplete="email"
                autoFocus
                value={emailForm.data.email}
                aria-invalid={emailForm.errors.email ? true : undefined}
                onChange={(event) => emailForm.setData("email", event.target.value)}
              />
              {emailForm.errors.email ? (
                <p className="text-destructive">{emailForm.errors.email}</p>
              ) : null}
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={emailForm.processing}
                onClick={() => setEditingEmail(false)}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={emailForm.processing}>
                {emailForm.processing ? "Saving…" : "Save email"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
      <AlertDialog
        open={askingToDeleteCredential}
        onOpenChange={(open) => {
          if (pending === null) setAskingToDeleteCredential(open);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete this credential?</AlertDialogTitle>
            <AlertDialogDescription>
              Continue to delete {selected?.label || selected?.type} in Keycloak? You will no longer
              be able to sign in with this credential.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={pending !== null}>Cancel</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={pending !== null}
              onClick={() => start("delete_credential", true)}
            >
              {pending === "delete_credential" ? "Opening Keycloak…" : "Delete credential"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
      <AlertDialog
        open={askingToDelete}
        onOpenChange={(open) => {
          if (pending === null) {
            setAskingToDelete(open);
            if (!open) setAnswer("");
          }
        }}
      >
        <AlertDialogContent>
          <form
            className="grid gap-4"
            onSubmit={(event) => {
              event.preventDefault();
              start("delete_account", true);
            }}
          >
            <AlertDialogHeader>
              <AlertDialogTitle>Delete your Janus account?</AlertDialogTitle>
              <AlertDialogDescription>
                Continue to permanently delete your Janus account? Domus will sign you out of this
                browser even if you cancel in Keycloak.
              </AlertDialogDescription>
            </AlertDialogHeader>
            <div className="space-y-2">
              <Label htmlFor="delete-account-answer">What is three times 4?</Label>
              <Input
                id="delete-account-answer"
                inputMode="numeric"
                autoComplete="off"
                autoFocus
                value={answer}
                onChange={(event) => setAnswer(event.target.value)}
              />
            </div>
            <AlertDialogFooter>
              <AlertDialogCancel disabled={pending !== null}>Cancel</AlertDialogCancel>
              <AlertDialogAction
                type="submit"
                variant="destructive"
                disabled={!answered || pending !== null}
              >
                {pending === "delete_account" ? "Opening Keycloak…" : "Confirm"}
              </AlertDialogAction>
            </AlertDialogFooter>
          </form>
        </AlertDialogContent>
      </AlertDialog>
    </Layout>
  );
}
