import { Head } from "@inertiajs/react";

import Layout from "@/components/layout";

const TITLE_TEXT = `
      ██╗ █████╗ ███╗   ██╗██╗   ██╗███████╗
      ██║██╔══██╗████╗  ██║██║   ██║██╔════╝
      ██║███████║██╔██╗ ██║██║   ██║███████╗
 ██   ██║██╔══██║██║╚██╗██║██║   ██║╚════██║
 ╚█████╔╝██║  ██║██║ ╚████║╚██████╔╝███████║
  ╚════╝ ╚═╝  ╚═╝╚═╝  ╚═══╝ ╚═════╝ ╚══════╝

 ██████╗  ██████╗ ███╗   ███╗██╗   ██╗███████╗
 ██╔══██╗██╔═══██╗████╗ ████║██║   ██║██╔════╝
 ██║  ██║██║   ██║██╔████╔██║██║   ██║███████╗
 ██║  ██║██║   ██║██║╚██╔╝██║██║   ██║╚════██║
 ██████╔╝╚██████╔╝██║ ╚═╝ ██║╚██████╔╝███████║
 ╚═════╝  ╚═════╝ ╚═╝     ╚═╝ ╚═════╝ ╚══════╝
`;

interface HomeProps {
  health: {
    status: string;
    framework: string;
    version: string;
  };
}

export default function Home({ health }: HomeProps) {
  const connected = health.status === "connected";

  return (
    <Layout>
      <Head title="Home" />
      <div className="container mx-auto max-w-3xl px-4 py-2">
        <pre className="overflow-x-auto font-mono text-sm">{TITLE_TEXT}</pre>
        <div className="grid gap-6">
          <section className="rounded-lg border p-4">
            <h2 className="mb-2 font-medium">Server Status</h2>
            <div className="flex items-center gap-2">
              <div
                className={`h-2 w-2 rounded-full ${connected ? "bg-green-500" : "bg-red-500"}`}
              />
              <span className="text-muted-foreground text-sm">
                {connected
                  ? `Connected (${health.framework} ${health.version})`
                  : "Disconnected"}
              </span>
            </div>
          </section>
        </div>
      </div>
    </Layout>
  );
}
