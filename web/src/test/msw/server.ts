import { setupServer } from 'msw/node';
import { defaultHandlers } from './handlers';

/** The MSW server of the web tests; src/test/setup.ts starts and stops it (A-15). */
export const server = setupServer(...defaultHandlers);
