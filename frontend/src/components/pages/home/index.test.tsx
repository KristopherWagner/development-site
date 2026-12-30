import '@testing-library/jest-dom';
import { render, screen } from '@testing-library/react';

import IndexPage from '.';

describe('home page unit tests', () => {
  it('renders links to my hobbies', () => {
    render(<IndexPage />);
    expect(
      screen.getByRole('link', {
        name: 'Navigate to the archived wedding website',
      }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole('link', { name: 'follow my journey on Printables' }),
    ).toBeInTheDocument();
  });

  it('renders the Lightning Fitness Challenge login link when enabled', () => {
    render(<IndexPage />);
    expect(screen.getByText(/Already a member\?/i)).toBeInTheDocument();
    expect(
      screen.getByRole('link', { name: 'Log in to your dashboard' }),
    ).toHaveAttribute('href', '/lightning-fitness-challenge/');
  });
});
