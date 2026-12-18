import '@testing-library/jest-dom';
import { type Mock, rs } from '@rstest/core';
import { act, render, screen } from '@testing-library/react';
import { useAuth } from 'react-oidc-context';

import LightningFitnessChallenge from '.';
import { LoginRedirect } from './LoginRedirect';

const fetchMock = rs.fn();
let tokenId = 0;

rs.mock('react-oidc-context', () => ({
  useAuth: rs.fn(),
  withAuthenticationRequired: (Component: any) => (props: any) => (
    <Component {...props} />
  ),
}));

rs.mock('../../../routes/lightning-fitness-challenge', () => ({
  Route: { to: '/lightning-fitness-challenge/' },
}));

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
    text: async () => JSON.stringify(body),
  } as Response;
}

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

describe('lightning-fitness-challenge route unit tests', () => {
  beforeEach(() => {
    rs.clearAllMocks();
    fetchMock.mockReset();
    window.fetch = fetchMock as typeof fetch;
    tokenId += 1;
    (useAuth as Mock).mockReturnValue({
      isAuthenticated: true,
      user: {
        access_token: `cognito-access-token-${tokenId}`,
        profile: { name: 'John Doe' },
      },
    });
  });

  afterEach(() => {
    rs.restoreAllMocks();
  });

  it('renders LoginRedirect component', () => {
    render(<LoginRedirect />);
    expect(
      screen.getByText(/Redirecting to the login page.../i),
    ).toBeInTheDocument();
  });

  it('shows a loading fallback while checking link status and then renders the linked state', async () => {
    const pending = deferred<Response>();
    fetchMock.mockReturnValue(pending.promise);

    await act(async () => {
      render(<LightningFitnessChallenge />);
    });

    expect(screen.getByRole('status')).toHaveTextContent(
      /Checking your Strava connection.../i,
    );
    expect(fetchMock).toHaveBeenCalledWith('/v1/me/strava-link', {
      headers: {
        Authorization: `Bearer cognito-access-token-${tokenId}`,
      },
    });

    await act(async () => {
      pending.resolve(jsonResponse({ linked: true }));
    });

    expect(
      screen.getByText(/Strava is linked. Redirecting to your dashboard/i),
    ).toBeInTheDocument();
    expect(screen.getByText(/Welcome, John Doe\./i)).toBeInTheDocument();
  });

  it('shows that Strava linking is not available when the user has no link', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ linked: false }));

    await act(async () => {
      render(<LightningFitnessChallenge />);
    });

    expect(
      screen.getByText(/Your Strava account is not linked yet/i),
    ).toBeInTheDocument();
    expect(
      screen.getByText(/Strava authorization is not available yet/i),
    ).toBeInTheDocument();
  });

  it('deduplicates requests for the same access token across rerenders', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ linked: true }));

    let rerender!: (ui: React.ReactElement) => void;
    await act(async () => {
      ({ rerender } = render(<LightningFitnessChallenge />));
    });

    expect(
      screen.getByText(/Strava is linked. Redirecting to your dashboard/i),
    ).toBeInTheDocument();

    await act(async () => {
      rerender(<LightningFitnessChallenge />);
    });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('renders the error boundary and does not retry failed requests for the same token', async () => {
    const consoleErrorSpy = rs
      .spyOn(console, 'error')
      .mockImplementation(() => {});
    fetchMock.mockResolvedValue(
      jsonResponse({ code: 'internal_error', message: 'boom' }, 500),
    );

    let rerender!: (ui: React.ReactElement) => void;
    await act(async () => {
      ({ rerender } = render(<LightningFitnessChallenge />));
    });

    expect(
      screen.getByText(/Unable to check your Strava connection \(HTTP 500\)/i),
    ).toBeInTheDocument();

    await act(async () => {
      rerender(<LightningFitnessChallenge />);
    });
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(consoleErrorSpy).toHaveBeenCalled();
  });

  it('shows an auth error without calling fetch when no access token is present', async () => {
    rs.spyOn(console, 'error').mockImplementation(() => {});
    (useAuth as Mock).mockReturnValue({
      isAuthenticated: false,
      user: null,
    });

    await act(async () => {
      render(<LightningFitnessChallenge />);
    });

    expect(
      screen.getByText(/Authentication is required\./i),
    ).toBeInTheDocument();
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
