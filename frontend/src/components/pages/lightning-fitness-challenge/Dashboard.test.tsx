import '@testing-library/jest-dom';
import { rs } from '@rstest/core';
import { render, screen } from '@testing-library/react';

import Dashboard from './Dashboard';

rs.mock('../../../routes/lightning-fitness-challenge/dashboard', () => ({
  Route: { to: '/lightning-fitness-challenge/dashboard' },
}));

describe('lightning-fitness-challenge dashboard unit tests', () => {
  it('renders the welcome message', () => {
    render(<Dashboard />);
    expect(
      screen.getByText('Welcome to the Lightning Fitness Club'),
    ).toBeInTheDocument();
  });
});
