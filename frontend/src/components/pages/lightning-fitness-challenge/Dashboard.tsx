import { hostedUrl } from '../../../constants';
import { Route } from '../../../routes/lightning-fitness-challenge/dashboard';

import Footer from '../../Footer';
import HomeLink from '../../Footer/HomeLink';
import Header from '../../Header';
import Seo from '../../SEO';

export default function Dashboard() {
  return (
    <>
      <Seo
        description="A place for Lightning Fans to stay healthy and support their team"
        imageUrl=""
        title="Lightning Fitness Challenge Dashboard"
        url={hostedUrl + Route.to}
      />

      <Header>Lightning Fitness Challenge</Header>

      <main>
        <p>Welcome to the Lightning Fitness Club</p>
      </main>

      <Footer>
        <HomeLink />
      </Footer>
    </>
  );
}
