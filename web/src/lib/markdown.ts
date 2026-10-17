/**
 * The link schemes a Description may carry (P-10). Everything else — `javascript:`,
 * relative paths, `ftp:` — is rejected by the editor and rendered inert.
 */
const ALLOWED_LINK_SCHEMES: readonly string[] = ['http:', 'https:', 'mailto:', 'tel:'];

/**
 * isAllowedLinkHref tells whether a Description link may be followed (P-10): only
 * `http`, `https`, `mailto` and `tel` links, compared case-insensitively on the
 * trimmed value. Anything that is not a string is rejected.
 */
export function isAllowedLinkHref(href: unknown): boolean {
  if (typeof href !== 'string') {
    return false;
  }

  const value = href.trim().toLowerCase();

  return ALLOWED_LINK_SCHEMES.some((scheme) => value.startsWith(scheme));
}

/**
 * normalizeMarkdown is the one form of a Description that the app compares and
 * stores: LF line endings and no trailing newlines. Two texts that differ only in
 * those are the same Description, so a save can be skipped.
 */
export function normalizeMarkdown(md: string): string {
  return md.replace(/\r\n/g, '\n').replace(/\n+$/, '');
}
