import { StrictMode, useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { Gallery } from './Gallery.tsx';
import { Viewer } from './Viewer.tsx';

/** The gallery route lives in the hash: `#/view/<ID>/<variant slug>` opens the frame viewer. */
function parseHash(hash: string): { id: string; slug: string } | null {
  const match = /^#\/view\/([^/]+)\/([^/]+)$/.exec(hash);
  return match === null
    ? null
    : { id: decodeURIComponent(match[1] ?? ''), slug: decodeURIComponent(match[2] ?? '') };
}

function App() {
  const [hash, setHash] = useState(window.location.hash);

  useEffect(() => {
    const onChange = () => setHash(window.location.hash);
    window.addEventListener('hashchange', onChange);
    return () => window.removeEventListener('hashchange', onChange);
  }, []);

  const view = parseHash(hash);

  return view === null ? <Gallery /> : <Viewer id={view.id} slug={view.slug} />;
}

const container = document.getElementById('root');

if (container === null) {
  throw new Error('#root is missing in index.html');
}

document.body.style.margin = '0';
document.body.style.background = '#e9e9ee';
document.body.style.fontFamily = 'system-ui, sans-serif';
document.body.style.color = '#1d1d1f';

createRoot(container).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
