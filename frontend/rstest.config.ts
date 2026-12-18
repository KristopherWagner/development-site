import { withRsbuildConfig } from '@rstest/adapter-rsbuild';
import { defineConfig } from '@rstest/core';

export default defineConfig({
  extends: withRsbuildConfig({ cwd: import.meta.dirname }),
  globals: true,
  clearMocks: true,
  testEnvironment: 'jsdom',
  setupFiles: ['./setupTests.tsx'],
  include: ['**/*.{spec,test}.{js,ts,jsx,tsx}'],
  source: {
    define: {
      'import.meta.env.DEV': JSON.stringify(true),
      'import.meta.env.PUBLIC_LFC_API_BASE_URL': JSON.stringify(''),
    },
  },
  coverage: {
    enabled: true,
    provider: 'v8',
    reportsDirectory: 'coverage',
    include: ['src/**/*.{js,ts,tsx}'],
    exclude: [
      '**/*.d.ts',
      '**/routeTree.gen.ts',
      '**/__root.tsx',
      'src/index.tsx',
      'src/routes/**',
      'src/dev-api.ts',
    ],
  },
});
