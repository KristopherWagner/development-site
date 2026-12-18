import { rs } from '@rstest/core';
import * as actualRouter from '@tanstack/react-router' with {
  rstest: 'importActual',
};
import { TextDecoder, TextEncoder } from 'util';

Object.assign(global, { TextDecoder, TextEncoder });

rs.mock('@tanstack/react-router', () => ({
  ...actualRouter,
  createFileRoute: (to: string) => () => ({
    to,
    useParams: rs.fn(() => ({})),
  }),
  Link: ({ to, ...props }: { to?: string; [key: string]: unknown }) => (
    <a {...props} href={to} role="link" />
  ),
}));
