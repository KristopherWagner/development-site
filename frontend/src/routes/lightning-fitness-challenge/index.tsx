import { createFileRoute } from '@tanstack/react-router';
import { withAuthenticationRequired } from 'react-oidc-context';

import LightningFitnessChallenge from '../../components/pages/lightning-fitness-challenge';
import { LoginRedirect } from '../../components/pages/lightning-fitness-challenge/LoginRedirect';

const AuthenticatedLightningFitnessChallenge = withAuthenticationRequired(
  () => <LightningFitnessChallenge />,
  { OnRedirecting: LoginRedirect },
);

export const Route = createFileRoute('/lightning-fitness-challenge/')({
  loader: () => {
    if (!import.meta.env.DEV && import.meta.env.PUBLIC_ENABLE_LFC === 'false') {
      throw Route.redirect({ to: '..' });
    }
  },
  component: AuthenticatedLightningFitnessChallenge,
});
