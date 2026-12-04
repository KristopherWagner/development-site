import { useAuth } from 'react-oidc-context';

import { hostedUrl } from '../../../constants';
import { Route } from '../../../routes/lightning-fitness-challenge';

import Footer from '../../Footer';
import HomeLink from '../../Footer/HomeLink';
import Header from '../../Header';
import Seo from '../../SEO';

export function LightningFitnessChallenge() {
  const auth = useAuth();

  return (
    <>
      <Seo
        description="A place for Lightning Fans to stay healthy and support their team"
        imageUrl=""
        title="Lightning Fitness Challenge on Strava"
        url={hostedUrl + Route.to}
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
