import type { RequestHandler } from '@rsbuild/core';

const linkStatusPath = '/v1/me/strava-link';

export function createLinkStatusMock(linked: boolean): RequestHandler {
  return (request, response, next) => {
    const requestUrl = new URL(request.url ?? '/', 'http://localhost');
    if (requestUrl.pathname !== linkStatusPath) {
      next();
      return;
    }

    response.setHeader('Content-Type', 'application/json');

    if (request.method !== 'GET') {
      response.statusCode = 405;
      response.end(
        JSON.stringify({
          code: 'method_not_allowed',
          message: 'Only GET is supported.',
        }),
      );
      return;
    }

    const authorization = request.headers.authorization;
    if (
      typeof authorization !== 'string' ||
      !/^Bearer\s+\S+$/i.test(authorization)
    ) {
      response.statusCode = 401;
      response.end(
        JSON.stringify({
          code: 'unauthorized',
          message: 'Authentication is required.',
        }),
      );
      return;
    }

    response.statusCode = 200;
    response.end(JSON.stringify({ linked }));
  };
}
