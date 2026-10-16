/** A location enough for the login path: React Router `Location` fits it. */
export interface NextLocation {
  pathname: string;
  search: string;
}

/** True for a character below U+0020 or U+007F, which browsers strip out of a URL. */
function hasControlCharacter(value: string): boolean {
  for (const character of value) {
    const code = character.codePointAt(0) ?? 0;

    if (code < 0x20 || code === 0x7f) {
      return true;
    }
  }

  return false;
}

/**
 * safeNext returns the `next` parameter only when it is a same-origin path that
 * is not the login page itself, else `/` (P-17). Browsers treat `/\evil.com`
 * like `//evil.com` and strip tabs and newlines inside URLs, so a backslash or
 * a control character is rejected before the origin check.
 */
export function safeNext(raw: string | null): string {
  if (raw === null || raw === '' || !raw.startsWith('/') || raw.startsWith('//')) {
    return '/';
  }

  if (raw.includes('\\') || hasControlCharacter(raw)) {
    return '/';
  }

  let url: URL;
  try {
    url = new URL(raw, window.location.origin);
  } catch {
    return '/';
  }

  if (url.origin !== window.location.origin || url.pathname === '/login') {
    return '/';
  }

  return raw;
}

/** The login URL that carries the requested location as `next` (P-17). */
export function loginPath(loc: NextLocation): string {
  if (loc.pathname === '/login') {
    return '/login';
  }

  return `/login?next=${encodeURIComponent(loc.pathname + loc.search)}`;
}
