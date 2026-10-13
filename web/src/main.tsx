import { MantineProvider } from '@mantine/core';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import '@mantine/core/styles.css';

const container = document.getElementById('root');

if (container === null) {
  throw new Error('#root is missing in index.html');
}

createRoot(container).render(
  <StrictMode>
    <MantineProvider defaultColorScheme="auto">{null}</MantineProvider>
  </StrictMode>,
);
