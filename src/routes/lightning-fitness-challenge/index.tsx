import { createFileRoute } from '@tanstack/react-router';
import { useAuth, withAuthenticationRequired } from 'react-oidc-context';

import Footer from '../../components/Footer';
import HomeLink from '../../components/Footer/HomeLink';
import Header from '../../components/Header';
import Seo from '../../components/SEO';

function LoginRedirect() {
  return (
    <>
      <Header>Lightning Fitness Challenge</Header>
      <main>
        <p>Redirecting to the login page...</p>
      </main>
    </>
  );
}

function LightningFitnessChallenge() {
  const auth = useAuth();

  if (!auth.isAuthenticated) {
    return (
      <>
        <Header>Lightning Fitness Challenge</Header>
        <main>
          <p>
            Welcome, please{' '}
            <button
              aria-label="sign in through Amazon cognito"
              onClick={() => auth.signinRedirect()}
            >
              Sign in
            </button>
          </p>
        </main>
      </>
    );
  }

  return (
    <>
      <Seo
        description="A place for Lightning Fans to stay healthy and support their team"
        imageUrl=""
        title="Lightning Fitness Challenge on Strava"
        url={'https://kwagner.dev' + Route.to}
      />

      <Header>Lightning Fitness Challenge</Header>

      <main>
        <p>
          Success! Thanks for signing in, {auth.user?.profile?.name ?? ''},
          you'll need to authorize Strava now.
        </p>
        Todo: Add Strava authorization and display the Lightning Fitness
        Challenge content here.
      </main>

      <Footer>
        <HomeLink />
      </Footer>
    </>
  );
}

export const Route = createFileRoute('/lightning-fitness-challenge/')({
  loader: () => {
    if (import.meta.env.PUBLIC_ENABLE_LFC === 'false') {
      throw Route.redirect({ to: '..' });
    }
  },
  component: withAuthenticationRequired(LightningFitnessChallenge, {
    OnRedirecting: LoginRedirect,
  }),
});
