/** The seed `now` of seed.md: Wed 2026-10-14 11:00 Europe/Moscow (08:00 UTC). */
export const SEED_NOW = Date.UTC(2026, 9, 14, 8, 0, 0);

/**
 * installClock makes `Date` run from `start` on: `new Date()` and `Date.now()`
 * answer `start` plus the real time since the call, so a frame reads as at the
 * seed `now` whatever the date of the viewer's machine. A Date built from a
 * value is untouched. Call it before the product modules run.
 */
export function installClock(start: number = SEED_NOW): void {
  const RealDate = Date;
  const offset = start - RealDate.now();
  const now = (): number => RealDate.now() + offset;

  function MockDate(this: unknown, ...args: unknown[]): unknown {
    if (new.target === undefined) {
      // `Date()` called as a function answers the current time as a string.
      return new RealDate(now()).toString();
    }

    return Reflect.construct(RealDate, args.length === 0 ? [now()] : args, new.target);
  }

  MockDate.prototype = RealDate.prototype;
  MockDate.now = now;
  MockDate.parse = RealDate.parse;
  MockDate.UTC = RealDate.UTC;

  globalThis.Date = MockDate as unknown as DateConstructor;
}
