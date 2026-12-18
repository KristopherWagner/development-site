import '@testing-library/jest-dom';
import { type Mock, rs } from '@rstest/core';
import { render, screen, waitFor } from '@testing-library/react';
import * as actualReact from 'react' with { rstest: 'importActual' };
import { useAuth } from 'react-oidc-context';

import LightningFitnessChallenge from '.';
import { LoginRedirect } from './LoginRedirect';

const fetchMock = rs.fn();
let mockLinkStatus: { linked: boolean } = { linked: false };
let tokenId = 0;

rs.mock('react-oidc-context', () => ({
  useAuth: rs.fn(),
  withAuthenticationRequired: (Component: any) => (props: any) => (
    <Component {...props} />
  ),
}));

rs.mock('react', () => ({
  ...actualReact,
  use: rs.fn(() => mockLinkStatus),
}));

rs.mock('../../../routes/lightning-fitness-challenge', () => ({
  Route: { to: '/lightning-fitness-challenge/' },
}));

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  } as Response;
}

describe('lightning-fitness-challenge route unit tests', () => {
  beforeEach(() => {
    rs.clearAllMocks();
    fetchMock.mockReset();
    window.fetch = fetchMock as typeof fetch;
    mockLinkStatus = { linked: false };
    tokenId += 1;
    (useAuth as Mock).mockReturnValue({
      isAuthenticated: true,
      user: {
        access_token: `cognito-access-token-${tokenId}`,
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

  it('checks link status with the Cognito access token and shows linked state', async () => {
    mockLinkStatus = { linked: true };
    fetchMock.mockResolvedValue(jsonResponse({ linked: true }));

    render(<LightningFitnessChallenge />);

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        '/v1/me/strava-link',
        expect.objectContaining({
          headers: {
            Authorization: `Bearer cognito-access-token-${tokenId}`,
          },
        }),
      );
    });
    expect(
      screen.getByText(/Strava is linked. Redirecting to your dashboard/i),
    ).toBeInTheDocument();
  });

  it('shows that Strava linking is not available when the user has no link', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ linked: false }));

    render(<LightningFitnessChallenge />);

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        '/v1/me/strava-link',
        expect.objectContaining({
          headers: {
            Authorization: `Bearer cognito-access-token-${tokenId}`,
          },
        }),
      );
    });
    expect(
      screen.getByText(/Your Strava account is not linked yet/i),
    ).toBeInTheDocument();
    expect(
      screen.getByText(/Strava authorization is not available yet/i),
    ).toBeInTheDocument();
  });
});
