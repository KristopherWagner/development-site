import '@testing-library/jest-dom';
import { render, screen } from '@testing-library/react';
import { useAuth } from 'react-oidc-context';
import { LightningFitnessChallenge } from '.';
import { LoginRedirect } from './LoginRedirect';

jest.mock('react-oidc-context', () => ({
  useAuth: jest.fn(),
  withAuthenticationRequired: (Component: any) => (props: any) => (
    <Component {...props} />
  ),
}));

describe('lightning-fitness-challenge route unit tests', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  it('renders LoginRedirect component', () => {
    render(<LoginRedirect />);
    expect(
      screen.getByText(/Redirecting to the login page.../i),
    ).toBeInTheDocument();
  });

  it('renders success message when authenticated', () => {
    (useAuth as jest.Mock).mockReturnValue({
      isAuthenticated: true,
      user: { profile: { name: 'John Doe' } },
    });

    render(<LightningFitnessChallenge />);
    expect(
      screen.getByText(/Success! Thanks for signing in, John Doe,/i),
    ).toBeInTheDocument();
    expect(
      screen.getByText(/you'll need to authorize Strava now/i),
    ).toBeInTheDocument();
  });
});
