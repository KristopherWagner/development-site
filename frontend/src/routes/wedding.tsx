import { createFileRoute } from '@tanstack/react-router';

import WeddingPage from '../components/pages/wedding';

export const Route = createFileRoute('/wedding')({
  component: WeddingPage,
});
