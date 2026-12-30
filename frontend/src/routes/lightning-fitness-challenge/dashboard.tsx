import { createFileRoute } from '@tanstack/react-router';
import { withAuthenticationRequired } from 'react-oidc-context';

import Dashboard from '../../components/pages/lightning-fitness-challenge/Dashboard';
import { LoginRedirect } from '../../components/pages/lightning-fitness-challenge/LoginRedirect';

const AuthenticatedDashboard = withAuthenticationRequired(() => <Dashboard />, {
  OnRedirecting: LoginRedirect,
});

export const Route = createFileRoute('/lightning-fitness-challenge/dashboard')({
  loader: () => {
    if (!import.meta.env.DEV && import.meta.env.PUBLIC_ENABLE_LFC === 'false') {
      throw Route.redirect({ to: '..' });
    }
  },
  component: AuthenticatedDashboard,
});
