import { Suspense, use } from 'react';
import { useAuth } from 'react-oidc-context';

import { hostedUrl } from '../../../constants';
import { Route } from '../../../routes/lightning-fitness-challenge';

import Footer from '../../Footer';
import HomeLink from '../../Footer/HomeLink';
import Header from '../../Header';
import Seo from '../../SEO';
import { CatchBoundary } from '@tanstack/react-router';

type LinkStatus = { linked: boolean };

const linkStatusCache = new Map<string, Promise<LinkStatus>>();

async function fetchLinkStatus(accessToken: string): Promise<LinkStatus> {
  const response = await fetch(
    `${import.meta.env.DEV ? '' : import.meta.env.PUBLIC_LFC_API_BASE_URL}/v1/me/strava-link`,
    {
      headers: { Authorization: `Bearer ${accessToken}` },
    },
  );

  if (!response.ok || response.status !== 200) {
    const errorBody = await response.text().catch(() => '');
    console.error(
      'Failed to check Strava link status',
      response.status,
      errorBody,
    );

    throw new Error(
      `Unable to check your Strava connection (HTTP ${response.status}). Please try again.`,
    );
  }

  return response.json();
}

function getLinkStatus(accessToken?: string): Promise<LinkStatus> {
  if (!accessToken) {
    return Promise.reject(new Error('Authentication is required.'));
  }

  const cached = linkStatusCache.get(accessToken);
  if (cached) {
    return cached;
  }

  const request = fetchLinkStatus(accessToken);
  linkStatusCache.set(accessToken, request);
  return request;
}

export default function LightningFitnessChallengeWrapper() {
  const auth = useAuth();
  const accessToken = auth.user?.access_token;
  const statusPromise = getLinkStatus(accessToken);

  return (
    <CatchBoundary
      getResetKey={() => accessToken ?? 'unauthenticated'}
      onCatch={(error) => console.error(JSON.stringify(error, null, 2))}
    >
      <Suspense
        fallback={<p role="status">Checking your Strava connection...</p>}
      >
        <LightningFitnessChallenge
          statusPromise={statusPromise}
          userName={auth.user?.profile?.name}
        />
      </Suspense>
    </CatchBoundary>
  );
}

function LightningFitnessChallenge({
  statusPromise,
  userName,
}: {
  navigateToDashboard?: (path: string) => void;
  statusPromise: Promise<LinkStatus>;
  userName?: string;
}) {
  const { linked } = use(statusPromise);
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

        {linked && <p>Strava is linked. Redirecting to your dashboard...</p>}

        {!linked && (
          <>
            <p>Your Strava account is not linked yet.</p>
            <p>Strava authorization is not available yet.</p>
          </>
        )}
      </main>

      <Footer>
        <HomeLink />
      </Footer>
    </>
  );
}
