/**
 * installTimeZone makes `zone` the browser time zone of the frame page: an
 * `Intl.DateTimeFormat` or a `Date#toLocale*String` call without a `timeZone`
 * option uses it, so `resolvedOptions().timeZone` (the sidebar hint of P-7)
 * reads `zone` whatever the zone of the viewer's machine. The product formats
 * every date through `Intl` with the Owner time zone (A-14.5), so Date's local
 * getters stay as they are. Only the frame page calls it, never the gallery.
 */
export function installTimeZone(zone: string): void {
  const RealDateTimeFormat = Intl.DateTimeFormat;

  function DateTimeFormat(
    locales?: string | string[],
    options?: Intl.DateTimeFormatOptions,
  ): Intl.DateTimeFormat {
    return new RealDateTimeFormat(locales, { ...options, timeZone: options?.timeZone ?? zone });
  }

  DateTimeFormat.prototype = RealDateTimeFormat.prototype;
  DateTimeFormat.supportedLocalesOf = RealDateTimeFormat.supportedLocalesOf;

  Object.defineProperty(Intl, 'DateTimeFormat', {
    value: DateTimeFormat,
    writable: true,
    configurable: true,
  });

  for (const name of ['toLocaleString', 'toLocaleDateString', 'toLocaleTimeString'] as const) {
    const real = Date.prototype[name];

    Object.defineProperty(Date.prototype, name, {
      value: function toLocale(
        this: Date,
        locales?: string | string[],
        options?: Intl.DateTimeFormatOptions,
      ): string {
        return real.call(this, locales, { ...options, timeZone: options?.timeZone ?? zone });
      },
      writable: true,
      configurable: true,
    });
  }
}
