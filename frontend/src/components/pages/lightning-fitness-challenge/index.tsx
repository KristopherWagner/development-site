import { Suspense, use } from 'react';
import { useAuth } from 'react-oidc-context';

import { hostedUrl } from '../../../constants';
import { Route } from '../../../routes/lightning-fitness-challenge';

import Footer from '../../Footer';
import HomeLink from '../../Footer/HomeLink';
import Header from '../../Header';
import Seo from '../../SEO';
import { CatchBoundary } from '@tanstack/react-router';

let cache = new Map();

type LinkStatus =
  | { kind: 'loading' }
  | { kind: 'linked' }
  | { kind: 'unlinked' }
  | { kind: 'error'; message: string };

async function getLinkStatus({
  accessToken,
}: {
  accessToken?: string;
}): Promise<LinkStatus> {
  if (cache.has(accessToken)) {
    return cache.get(accessToken);
  }

  const response = await fetch(
    `${import.meta.env.DEV ? '' : import.meta.env.PUBLIC_LFC_API_BASE_URL}/v1/me/strava-link`,
    {
      headers: { Authorization: `Bearer ${accessToken}` },
    },
  );

  if (!response.ok || response.status !== 200) {
    cache.set(accessToken, {
      kind: 'error',
      message: `HTTP ${response.status}`,
    });

    throw new Error(
      `Unable to check your Strava connection (HTTP ${response.status}). Please try again.`,
    );
  }

  cache.set(accessToken, response.json());
  return cache.get(accessToken);
}

export default function LightningFitnessChallengeWrapper() {
  const auth = useAuth();
  const accessToken = auth.user?.access_token;
  const status = use(getLinkStatus({ accessToken }));

  return (
    <CatchBoundary
      getResetKey={() => 'reset'}
      onCatch={(error) => console.error(JSON.stringify(error, null, 2))}
    >
      <Suspense
        fallback={<p role="status">Checking your Strava connection...</p>}
      >
        <LightningFitnessChallenge
          status={status}
          userName={auth.user?.profile?.name}
        />
      </Suspense>
    </CatchBoundary>
  );
}

function LightningFitnessChallenge({
  status,
  userName,
}: {
  navigateToDashboard?: (path: string) => void;
  status: LinkStatus;
  userName?: string;
}) {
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
        <p>Welcome, {userName ?? ''}.</p>

        {status.kind === 'linked' && (
          <p>Strava is linked. Redirecting to your dashboard...</p>
        )}

        {status.kind === 'unlinked' && (
          <>
            <p>Your Strava account is not linked yet.</p>
            <p>Strava authorization is not available yet.</p>
          </>
        )}

        {status.kind === 'error' && (
          <div role="alert">
            <p>{status.message}</p>
          </div>
        )}
      </main>

      <Footer>
        <HomeLink />
      </Footer>
    </>
  );
}
