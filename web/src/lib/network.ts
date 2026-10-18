import { useSyncExternalStore } from 'react';

/**
 * The network state of P-19: the browser says it is offline, or the server did
 * not answer (a failed fetch or a reverse proxy without the server behind it).
 */
export interface NetworkState {
  browserOffline: boolean;
  serverUnreachable: boolean;
}

type NetworkListener = () => void;

const listeners = new Set<NetworkListener>();

/** The state listeners see; a change replaces the object and notifies once. */
let state: NetworkState = initialState();

/** True once the two window listeners are on (P-19, Contracts). */
let windowListening = false;

function initialState(): NetworkState {
  return {
    // `navigator.onLine` is not a secure-context API (A-8, ADR 0005).
    browserOffline: typeof navigator !== 'undefined' && navigator.onLine === false,
    serverUnreachable: false,
  };
}

function onOffline(): void {
  setState({ ...state, browserOffline: true });
}

function onOnline(): void {
  setState({ ...state, browserOffline: false });
}

/** setState replaces the state only on a real change, then notifies (P-19). */
function setState(next: NetworkState): void {
  if (
    next.browserOffline === state.browserOffline &&
    next.serverUnreachable === state.serverUnreachable
  ) {
    return;
  }

  state = next;

  for (const listener of [...listeners]) {
    listener();
  }
}

function addWindowListeners(): void {
  if (windowListening) {
    return;
  }

  windowListening = true;
  window.addEventListener('offline', onOffline);
  window.addEventListener('online', onOnline);
}

function removeWindowListeners(): void {
  if (!windowListening) {
    return;
  }

  windowListening = false;
  window.removeEventListener('offline', onOffline);
  window.removeEventListener('online', onOnline);
}

/** getNetworkState is the current state; the same object until a change. */
export function getNetworkState(): NetworkState {
  return state;
}

/**
 * subscribeNetwork registers a listener and turns on the two window listeners on
 * the first call (P-19). The returned function removes the listener again.
 */
export function subscribeNetwork(listener: NetworkListener): () => void {
  addWindowListeners();
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}

/** reportNetworkFailure marks the server unreachable; the fetcher calls it. */
export function reportNetworkFailure(): void {
  setState({ ...state, serverUnreachable: true });
}

/** reportNetworkSuccess marks the server reachable again; the fetcher calls it. */
export function reportNetworkSuccess(): void {
  setState({ ...state, serverUnreachable: false });
}

/** useNetworkState is the state as a React value (P-19, `AppBanners`). */
export function useNetworkState(): NetworkState {
  return useSyncExternalStore(subscribeNetwork, getNetworkState);
}

/**
 * isGatewayFailure recognises a reverse proxy that has no server behind it: a
 * 502, 503 or 504 without the RFC 9457 Problem body of A-7 (Contracts).
 */
export function isGatewayFailure(response: Response): boolean {
  if (response.status !== 502 && response.status !== 503 && response.status !== 504) {
    return false;
  }

  return !(response.headers.get('Content-Type') ?? '').includes('application/problem+json');
}

/**
 * resetNetworkState returns the store to its initial state and removes the
 * window listeners; the tests call it so one file starts clean.
 */
export function resetNetworkState(): void {
  removeWindowListeners();
  listeners.clear();
  state = initialState();
}
