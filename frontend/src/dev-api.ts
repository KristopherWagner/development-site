import type { RequestHandler } from '@rsbuild/core';

const linkStatusPath = '/v1/me/strava-link';
const oauthStartPath = '/v1/me/strava/oauth/start';
const oauthCallbackPath = '/v1/strava/oauth/callback';
const dashboardPath = '/lightning-fitness-challenge/dashboard';
const challengePath = '/lightning-fitness-challenge';

function hasBearerToken(authorization: unknown): boolean {
  return typeof authorization === 'string' && /^Bearer\s+\S+$/i.test(authorization);
}

function writeJson(
  response: Parameters<RequestHandler>[1],
  statusCode: number,
  body: unknown,
): void {
  response.setHeader('Content-Type', 'application/json');
  response.statusCode = statusCode;
  response.end(JSON.stringify(body));
}

function writeRedirect(
  response: Parameters<RequestHandler>[1],
  location: string,
): void {
  response.statusCode = 302;
  response.setHeader('Location', location);
  response.setHeader('Cache-Control', 'no-store');
  response.end();
}

function hasRequiredScope(grantedScope: string): boolean {
  return grantedScope
    .split(',')
    .map((scope) => scope.trim())
    .some((scope) => scope === 'activity:read' || scope === 'activity:read_all');
}

export function createLinkStatusMock(initialLinked: boolean): RequestHandler {
  let linked = initialLinked;
  let pendingState: string | null = null;

  return (request, response, next) => {
    const requestUrl = new URL(request.url ?? '/', 'http://localhost');

    if (requestUrl.pathname === linkStatusPath) {
      if (request.method !== 'GET') {
        writeJson(response, 405, {
          code: 'method_not_allowed',
          message: 'Only GET is supported.',
        });
        return;
      }

      if (!hasBearerToken(request.headers.authorization)) {
        writeJson(response, 401, {
          code: 'unauthorized',
          message: 'Authentication is required.',
        });
        return;
      }

      writeJson(response, 200, { linked });
      return;
    }

    if (requestUrl.pathname === oauthStartPath) {
      if (request.method !== 'POST') {
        writeJson(response, 405, {
          code: 'method_not_allowed',
          message: 'Only POST is supported.',
        });
        return;
      }

      if (!hasBearerToken(request.headers.authorization)) {
        writeJson(response, 401, {
          code: 'unauthorized',
          message: 'Authentication is required.',
        });
        return;
      }

      if (linked) {
        writeJson(response, 409, {
          code: 'strava_already_linked',
          message: 'A Strava account is already linked.',
        });
        return;
      }

      pendingState = 'dev-oauth-state';
      const callbackUrl = new URL(oauthCallbackPath, 'http://localhost');
      callbackUrl.searchParams.set('state', pendingState);
      callbackUrl.searchParams.set('code', 'dev-auth-code');
      callbackUrl.searchParams.set('scope', 'activity:read');

      writeJson(response, 200, {
        authorizationUrl: callbackUrl.pathname + callbackUrl.search,
      });
      return;
    }

    if (requestUrl.pathname === oauthCallbackPath) {
      if (request.method !== 'GET') {
        writeJson(response, 405, {
          code: 'method_not_allowed',
          message: 'Only GET is supported.',
        });
        return;
      }

      const state = requestUrl.searchParams.get('state');
      if (!state || !pendingState || state !== pendingState) {
        writeJson(response, 400, {
          code: 'invalid_oauth_state',
          message: 'The authorization request is invalid or has expired.',
        });
        return;
      }
      pendingState = null;

      if (requestUrl.searchParams.get('error')) {
        writeRedirect(response, `${challengePath}?strava=denied`);
        return;
      }

      if (!requestUrl.searchParams.get('code')) {
        writeRedirect(response, `${challengePath}?strava=error`);
        return;
      }

      const grantedScope = requestUrl.searchParams.get('scope') ?? '';
      if (!hasRequiredScope(grantedScope)) {
        writeRedirect(response, `${challengePath}?strava=missing_scope`);
        return;
      }

      linked = true;
      writeRedirect(response, dashboardPath);
      return;
    }

    next();
  };
}
