/**
 * reloadPage reloads the SPA with the bundle the server now serves (P-19). It
 * lives in its own module because jsdom cannot spy on `window.location.reload`;
 * a test mocks this function instead.
 */
export function reloadPage(): void {
  window.location.reload();
}
