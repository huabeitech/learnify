import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTs from "eslint-config-next/typescript";

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  // Override default ignores of eslint-config-next.
  globalIgnores([
    // Default ignores of eslint-config-next:
    ".next/**",
    "content-editor/**",
    "question-editor/dist/**",
    "question-editor/test-results/**",
    "out/**",
    "build/**",
    "public/pdfjs/**",
    "next-env.d.ts",
  ]),
]);

export default eslintConfig;
