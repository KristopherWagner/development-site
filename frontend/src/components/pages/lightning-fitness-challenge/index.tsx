import { Suspense, use, useState } from 'react';
import { useAuth } from 'react-oidc-context';

import { hostedUrl } from '../../../constants';
import { Route } from '../../../routes/lightning-fitness-challenge';

import Footer from '../../Footer';
import HomeLink from '../../Footer/HomeLink';
import Header from '../../Header';
import Seo from '../../SEO';
import { CatchBoundary } from '@tanstack/react-router';

type LinkStatus = { linked: boolean };
type OAuthStartResponse = { authorizationUrl: string };

const linkStatusCache = new Map<string, Promise<LinkStatus>>();

const STRAVA_CALLBACK_MESSAGES: Record<string, string> = {
  denied:
    "Strava authorization was canceled. Connect Strava when you're ready.",
  missing_scope:
    'Read access to your Strava activities is required. Please try again and keep activity access enabled.',
  already_linked: 'That Strava account is already linked.',
  error: "We couldn't connect your Strava account. Please try again.",
};

function apiBaseUrl(): string {
  return import.meta.env.DEV ? '' : import.meta.env.PUBLIC_LFC_API_BASE_URL;
}

function readCallbackMessage(): string | null {
  const status = new URLSearchParams(window.location.search).get('strava');
  return status ? (STRAVA_CALLBACK_MESSAGES[status] ?? null) : null;
}

async function fetchLinkStatus(accessToken: string): Promise<LinkStatus> {
  const response = await fetch(`${apiBaseUrl()}/v1/me/strava-link`, {
    headers: { Authorization: `Bearer ${accessToken}` },
  });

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

async function startStravaOAuth(accessToken: string): Promise<string> {
  const response = await fetch(`${apiBaseUrl()}/v1/me/strava/oauth/start`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${accessToken}` },
  });

  if (response.status === 409) {
    throw new Error(
      'A Strava account is already linked. Refresh the page to continue.',
    );
  }

  if (!response.ok) {
    const errorBody = await response.text().catch(() => '');
    console.error('Failed to start Strava OAuth', response.status, errorBody);
    throw new Error('Unable to start Strava authorization. Please try again.');
  }

  const data: OAuthStartResponse = await response.json();
  if (!data.authorizationUrl) {
    throw new Error('Unable to start Strava authorization. Please try again.');
  }

  return data.authorizationUrl;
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

function defaultNavigate(url: string): void {
  window.location.assign(url);
}

export default function LightningFitnessChallengeWrapper({
  navigate = defaultNavigate,
}: {
  navigate?: (url: string) => void;
}) {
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
          accessToken={accessToken ?? ''}
          navigate={navigate}
          statusPromise={statusPromise}
          userName={auth.user?.profile?.name}
        />
      </Suspense>
    </CatchBoundary>
  );
}

function LightningFitnessChallenge({
  accessToken,
  navigate,
  statusPromise,
  userName,
}: {
  accessToken: string;
  navigate: (url: string) => void;
  statusPromise: Promise<LinkStatus>;
  userName?: string;
}) {
  const { linked } = use(statusPromise);
  const [isConnecting, setIsConnecting] = useState(false);
  const [connectError, setConnectError] = useState<string | null>(() =>
    readCallbackMessage(),
  );

  async function handleConnectStrava() {
    setIsConnecting(true);
    setConnectError(null);

    try {
      const authorizationUrl = await startStravaOAuth(accessToken);
      navigate(authorizationUrl);
    } catch (error) {
      setConnectError(
        error instanceof Error
          ? error.message
          : 'Unable to start Strava authorization. Please try again.',
      );
      setIsConnecting(false);
    }
  }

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
            <p>
              Connecting will redirect you to Strava to request read-only access
              to your activities.
            </p>
            {connectError && <p role="alert">{connectError}</p>}
            <button
              disabled={isConnecting}
              onClick={handleConnectStrava}
              type="button"
            >
              {isConnecting ? 'Connecting to Strava...' : 'Connect Strava'}
            </button>
          </>
        )}
      </main>

      <Footer>
        <HomeLink />
      </Footer>
    </>
  );
}
