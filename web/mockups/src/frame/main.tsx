import { goOffline, installFixtureApi, instanceIds, resolveRouteNames } from '../fixtures/api.ts';
import { installClock } from '../fixtures/clock.ts';
import { installColorScheme } from '../fixtures/scheme.ts';
import { installTimeZone } from '../fixtures/zone.ts';
import {
  defaultTimeZone,
  findFrame,
  frameName,
  variantFromSlug,
  variantPlay,
  variantSpec,
} from '../frames/registry.ts';

/**
 * The entry of `frame.html?frame=<ID>&variant=<d-light|d-dark|m-light|m-dark>`.
 * It installs the clock, the time zone, the color scheme and the fixture API
 * first, and only then loads the product modules, so they never see the real
 * environment. `play=0` leaves the play steps to `mockups:shots`.
 */
const params = new URLSearchParams(window.location.search);
const frame = findFrame(params.get('frame') ?? '');

if (frame === undefined) {
  document.body.textContent = `Unknown frame "${params.get('frame') ?? ''}"`;
  throw new Error('unknown frame');
}

const variant =
  variantFromSlug(params.get('variant') ?? '') ?? variantSpec(frame.variants[0] ?? 'D/L');

document.title = frameName(frame.id, variant.key);

installClock();
installTimeZone(frame.timeZone ?? defaultTimeZone);
installColorScheme(variant.scheme);
installFixtureApi({
  instance: frame.instance,
  overrides: frame.overrides ?? [],
  phases: frame.phases ?? [],
});

const url = resolveRouteNames(frame.url, instanceIds(frame.instance));

void Promise.all([import('./FrameApp.tsx'), frame.element?.()]).then(([{ renderFrame }, sheet]) =>
  renderFrame({
    url,
    steps: params.get('play') === '0' ? [] : variantPlay(frame, variant.key),
    afterRender: frame.network === 'offline' ? goOffline : undefined,
    element: sheet?.default,
  }),
);
