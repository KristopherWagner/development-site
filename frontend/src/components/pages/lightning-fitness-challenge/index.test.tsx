import '@testing-library/jest-dom';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { useAuth } from 'react-oidc-context';
import { LightningFitnessChallenge } from '.';
import { LoginRedirect } from './LoginRedirect';

const fetchMock = jest.fn();

jest.mock('react-oidc-context', () => ({
  useAuth: jest.fn(),
  withAuthenticationRequired: (Component: any) => (props: any) => (
    <Component {...props} />
  ),
}));

jest.mock('../../../routes/lightning-fitness-challenge', () => ({
  Route: { to: '/lightning-fitness-challenge/' },
}));

describe('lightning-fitness-challenge route unit tests', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    fetchMock.mockReset();
    window.fetch = fetchMock as typeof fetch;
    (useAuth as jest.Mock).mockReturnValue({
      isAuthenticated: true,
      user: {
        access_token: 'cognito-access-token',
        profile: { name: 'John Doe' },
      },
    });
  });

  it('renders LoginRedirect component', () => {
    render(<LoginRedirect />);
    expect(
      screen.getByText(/Redirecting to the login page.../i),
    ).toBeInTheDocument();
  });

  it('checks link status with the Cognito access token and redirects linked users', async () => {
    const navigateToDashboard = jest.fn();
    fetchMock.mockResolvedValue(
      jsonResponse({ linked: true }),
    );

    render(
      <LightningFitnessChallenge
        apiBaseUrl="https://api.kwagner.dev"
        navigateToDashboard={navigateToDashboard}
      />,
    );

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        'https://api.kwagner.dev/v1/me/strava-link',
        expect.objectContaining({
          headers: { Authorization: 'Bearer cognito-access-token' },
        }),
      );
      expect(navigateToDashboard).toHaveBeenCalledWith(
        '/lightning-fitness-challenge/dashboard',
      );
      expect(navigateToDashboard).toHaveBeenCalledTimes(1);
    });
    expect(
      screen.getByText(/Strava is linked. Redirecting to your dashboard/i),
    ).toBeInTheDocument();
  });

  it('shows that Strava linking is not available when the user has no link', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ linked: false }));

    render(
      <LightningFitnessChallenge apiBaseUrl="https://api.kwagner.dev" />,
    );

    expect(
      await screen.findByText(/Your Strava account is not linked yet/i),
    ).toBeInTheDocument();
    expect(
      screen.getByText(/Strava authorization is not available yet/i),
    ).toBeInTheDocument();
  });

  it('shows an error and retries the link-status request', async () => {
    fetchMock
      .mockResolvedValueOnce(jsonResponse({}, 503))
      .mockResolvedValueOnce(jsonResponse({ linked: false }));

    render(
      <LightningFitnessChallenge apiBaseUrl="https://api.kwagner.dev" />,
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      /Unable to check your Strava connection/i,
    );
    fireEvent.click(screen.getByRole('button', { name: /retry/i }));

    expect(
      await screen.findByText(/Your Strava account is not linked yet/i),
    ).toBeInTheDocument();
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it('does not call the API without an access token', async () => {
    (useAuth as jest.Mock).mockReturnValue({
      isAuthenticated: true,
      user: { profile: { name: 'John Doe' } },
    });

    render(
      <LightningFitnessChallenge apiBaseUrl="https://api.kwagner.dev" />,
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      /sign-in session is unavailable/i,
    );
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('reports a missing API base URL without sending a request', async () => {
    render(<LightningFitnessChallenge apiBaseUrl="" />);

    expect(await screen.findByRole('alert')).toHaveTextContent(
      /API URL is not configured/i,
    );
    expect(
      screen.queryByRole('button', { name: /retry/i }),
    ).not.toBeInTheDocument();
    expect(fetchMock).not.toHaveBeenCalled();
  });
});

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  } as Response;
}
