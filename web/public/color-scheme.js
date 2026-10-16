(() => {
  try {
    const stored = window.localStorage.getItem('mantine-color-scheme-value');
    const colorScheme =
      stored === 'light' || stored === 'dark' || stored === 'auto' ? stored : 'auto';
    const resolved =
      colorScheme !== 'auto'
        ? colorScheme
        : window.matchMedia('(prefers-color-scheme: dark)').matches
          ? 'dark'
          : 'light';
    document.documentElement.setAttribute('data-mantine-color-scheme', resolved);
  } catch {
    // Storage or matchMedia is unavailable: MantineProvider sets the attribute after load.
  }
})();
