import { Head } from "@inertiajs/react";

import Layout from "@/components/layout";

interface ErrorProps {
  error: {
    status: number;
    message: string;
  };
}

export default function Error({ error }: ErrorProps) {
  return (
    <Layout>
      <Head title={`Error ${error.status}`} />
      <div className="flex min-h-[60vh] items-center justify-center px-6">
        <div className="text-muted-foreground flex items-center gap-4">
          <span className="border-border text-foreground border-r pr-4 text-lg font-medium">
            {error.status}
          </span>
          <p className="text-sm">{error.message}</p>
        </div>
      </div>
    </Layout>
  );
}
