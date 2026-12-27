// Verify the artifacts a registry consumer would receive, outside the workspace.
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dirname, "..");
const consumer = mkdtempSync(join(tmpdir(), "domus-packages-"));
const run = (command, args, cwd = consumer) =>
  execFileSync(command, args, { cwd, stdio: "inherit" });
const write = (file, data) => writeFileSync(join(consumer, file), data);
const json = (file, data) => write(file, JSON.stringify(data));

try {
  for (const name of ["config", "ui"]) {
    run(
      "bun",
      ["pm", "pack", "--filename", join(consumer, `${name}.tgz`), "--quiet"],
      join(root, "packages", name),
    );
  }
  const { devDependencies, dependencies } = JSON.parse(readFileSync(join(root, "package.json")));
  json("package.json", {
    private: true,
    type: "module",
    dependencies: {
      "@janus-iam/config": "file:./config.tgz",
      "@janus-iam/ui": "file:./ui.tgz",
      react: dependencies.react,
      "react-dom": dependencies["react-dom"],
      "next-themes": dependencies["next-themes"],
      sonner: dependencies.sonner,
      tailwindcss: devDependencies.tailwindcss,
    },
    devDependencies: {
      typescript: devDependencies.typescript,
      "@types/react": devDependencies["@types/react"],
      "@types/react-dom": devDependencies["@types/react-dom"],
      postcss: "^8.5.0",
    },
  });
  run("bun", ["install", "--linker", "isolated"]);
  for (const name of ["config", "ui"]) {
    const manifest = readFileSync(
      join(consumer, "node_modules/@janus-iam", name, "package.json"),
      "utf8",
    );
    assert.doesNotMatch(manifest, /"(?:workspace|catalog):/);
    assert.notEqual(JSON.parse(manifest).private, true);
  }
  const components = readdirSync(join(root, "packages/ui/src/components"))
    .filter((name) => name.endsWith(".tsx"))
    .map((name) => name.slice(0, -4));
  const imports = components.map((name) => `import "@janus-iam/ui/components/${name}";`).join("\n");
  json("tsconfig.json", {
    extends: "@janus-iam/config/tsconfig.base.json",
    compilerOptions: {
      jsx: "react-jsx",
      lib: ["ESNext", "DOM", "DOM.Iterable"],
      skipLibCheck: false,
    },
    include: ["consumer.tsx"],
  });
  write(
    "consumer.tsx",
    `${imports}
    import { Button } from "@janus-iam/ui/components/button";
    import { cn } from "@janus-iam/ui/lib/utils";
    import { annuaire, identiconFullUrl, photoFullUrl } from "@janus-iam/ui/lib/urls";
    export const example = <Button variant="outline" className={cn("px-2")}>Test</Button>;
    export const urls = [photoFullUrl("1.jpg"), identiconFullUrl("alice"), annuaire[0]?.href];
  `,
  );
  run("bun", ["run", "tsc", "--noEmit"]);
  write(
    "consumer.mjs",
    `${imports}
    import assert from "node:assert/strict";
    import { createElement } from "react";
    import { renderToStaticMarkup } from "react-dom/server";
    import { Button } from "@janus-iam/ui/components/button";
    import { annuaire, identiconFullUrl, photoFullUrl } from "@janus-iam/ui/lib/urls";
    import config from "@janus-iam/ui/postcss.config";
    import postcss from "postcss";
    assert.match(renderToStaticMarkup(createElement(Button, null, "Test")), /data-slot="button"/);
    assert.equal(
      photoFullUrl("42.jpg?v=123"),
      "https://axqnak7nlbme.compat.objectstorage.eu-paris-1.oraclecloud.com/janus-pictures/42.jpg?v=123",
    );
    assert.equal(identiconFullUrl("alice"), "https://signature.getjanus.eu/v1/alice.svg");
    assert.equal(
      annuaire.find((link) => link.id === "domus")?.href,
      "https://domus.getjanus.eu",
    );
    assert.equal(
      annuaire.find((link) => link.id === "account")?.href,
      "https://auth.getjanus.eu/realms/prod/account/",
    );
    const { css } = await postcss(config.plugins).process('@import "@janus-iam/ui/globals.css";', { from: "consumer.css" });
    assert.match(css, /\\.bg-primary\\s*\\{/);
    assert.match(css, /--background:/);
  `,
  );
  run("bun", ["consumer.mjs"]);
  if (Bun.which("node")) run("node", ["consumer.mjs"]);
  console.log(
    `Verified both tarballs, ${components.length} component exports, declarations, and CSS.`,
  );
} finally {
  rmSync(consumer, { recursive: true, force: true });
}
