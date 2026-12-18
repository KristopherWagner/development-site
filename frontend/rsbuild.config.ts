import { defineConfig } from '@rsbuild/core';
import { pluginReact } from '@rsbuild/plugin-react';
import { pluginTypedCSSModules } from '@rsbuild/plugin-typed-css-modules';
import { TanStackRouterRspack } from '@tanstack/router-plugin/rspack';

import { createLinkStatusMock } from './src/dev-api.ts';

export default defineConfig({
  html: {
    template: './static/index.html',
  },
  plugins: [pluginReact(), pluginTypedCSSModules()],
  server: {
    setup: ({ action, server }) => {
      if (action === 'dev') {
        server.middlewares.use(
          createLinkStatusMock(process.env.LFC_MOCK_LINKED === 'true'),
        );
      }
    },
  },
  tools: {
    rspack: {
      plugins: [
        TanStackRouterRspack({
          routeFileIgnorePattern: '(.css)|(.test.tsx)',
          target: 'react',
          autoCodeSplitting: true,
        }),
      ],
    },
  },
});
