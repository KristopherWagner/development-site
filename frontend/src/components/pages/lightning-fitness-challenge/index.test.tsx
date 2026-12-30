import '@testing-library/jest-dom';
import { type Mock, rs } from '@rstest/core';
import { act, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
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
    window.history.replaceState({}, '', '/lightning-fitness-challenge');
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

  it('renders the permission notice and Connect Strava button when unlinked', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ linked: false }));

    await act(async () => {
      render(<LightningFitnessChallenge />);
    });

    expect(
      screen.getByText(/Your Strava account is not linked yet/i),
    ).toBeInTheDocument();
    expect(
      screen.getByText(/read-only access to your activities/i),
    ).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: /Connect Strava/i }),
    ).toBeInTheDocument();
  });

  it('starts Strava OAuth on button click and navigates to authorizationUrl', async () => {
    const user = userEvent.setup();
    const navigate = rs.fn();
    const pendingStart = deferred<Response>();
    const authUrl =
      'https://www.strava.com/oauth/authorize?client_id=12345&response_type=code&state=abc';

    fetchMock
      .mockResolvedValueOnce(jsonResponse({ linked: false }))
      .mockReturnValueOnce(pendingStart.promise);

    await act(async () => {
      render(<LightningFitnessChallenge navigate={navigate} />);
    });

    const button = screen.getByRole('button', { name: /Connect Strava/i });
    await user.click(button);

    expect(button).toBeDisabled();
    expect(button).toHaveTextContent(/Connecting to Strava.../i);
    expect(fetchMock).toHaveBeenNthCalledWith(2, '/v1/me/strava/oauth/start', {
      method: 'POST',
      headers: {
        Authorization: `Bearer cognito-access-token-${tokenId}`,
      },
    });

    await act(async () => {
      pendingStart.resolve(jsonResponse({ authorizationUrl: authUrl }));
    });

    expect(navigate).toHaveBeenCalledWith(authUrl);
  });

  it('shows an error alert and re-enables the button when starting Strava OAuth fails', async () => {
    const user = userEvent.setup();
    const navigate = rs.fn();
    rs.spyOn(console, 'error').mockImplementation(() => {});

    fetchMock
      .mockResolvedValueOnce(jsonResponse({ linked: false }))
      .mockResolvedValueOnce(
        jsonResponse({ code: 'internal_error', message: 'boom' }, 500),
      );

    await act(async () => {
      render(<LightningFitnessChallenge navigate={navigate} />);
    });

    await user.click(screen.getByRole('button', { name: /Connect Strava/i }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      /Unable to start Strava authorization\. Please try again\./i,
    );
    expect(
      screen.getByRole('button', { name: /Connect Strava/i }),
    ).toBeEnabled();
    expect(navigate).not.toHaveBeenCalled();
  });

  it('shows a specific message when OAuth start returns 409 already linked', async () => {
    const user = userEvent.setup();
    const navigate = rs.fn();

    fetchMock
      .mockResolvedValueOnce(jsonResponse({ linked: false }))
      .mockResolvedValueOnce(
        jsonResponse(
          {
            code: 'strava_already_linked',
            message: 'A Strava account is already linked.',
          },
          409,
        ),
      );

    await act(async () => {
      render(<LightningFitnessChallenge navigate={navigate} />);
    });

    await user.click(screen.getByRole('button', { name: /Connect Strava/i }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      /already linked/i,
    );
    expect(navigate).not.toHaveBeenCalled();
  });

  it.each([
    ['denied', /Strava authorization was canceled/i],
    ['missing_scope', /Read access to your Strava activities is required/i],
    ['already_linked', /That Strava account is already linked/i],
    ['error', /We couldn't connect your Strava account/i],
  ])('displays a safe status message for ?strava=%s', async (status, pattern) => {
    window.history.replaceState(
      {},
      '',
      `/lightning-fitness-challenge?strava=${status}`,
    );
    fetchMock.mockResolvedValue(jsonResponse({ linked: false }));

    await act(async () => {
      render(<LightningFitnessChallenge />);
    });

    expect(screen.getByRole('alert')).toHaveTextContent(pattern);
    expect(
      screen.getByRole('button', { name: /Connect Strava/i }),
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
