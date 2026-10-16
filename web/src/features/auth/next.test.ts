import { describe, expect, it } from 'vitest';
import { loginPath, safeNext } from './next';

describe('safeNext', () => {
  it('keeps same-origin paths', () => {
    expect(safeNext('/projects/1?task=5')).toBe('/projects/1?task=5');
    expect(safeNext('/')).toBe('/');
  });

  it('rejects unsafe next', () => {
    const unsafe = [
      null,
      '',
      'projects',
      '//evil.com',
      '/\\evil.com',
      'https://evil.com',
      '/\t/evil.com',
      '/login?next=/x',
    ];

    for (const raw of unsafe) {
      expect(safeNext(raw)).toBe('/');
    }
  });
});

describe('loginPath', () => {
  it('builds the login path', () => {
    expect(loginPath({ pathname: '/projects/1', search: '?task=5' })).toBe(
      '/login?next=%2Fprojects%2F1%3Ftask%3D5',
    );
    expect(loginPath({ pathname: '/login', search: '' })).toBe('/login');
  });
});
