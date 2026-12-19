import { expect, it } from 'vitest';
import { logoutUrl } from './logoutUrl';

it.each([
  ['shugraph.example', 'https://auth.shugraph.example/logout?rd=https%3A%2F%2Fshugraph.example%2F'],
  [
    'pr-72.shugraph.example',
    'https://auth.shugraph.example/logout?rd=https%3A%2F%2Fpr-72.shugraph.example%2F',
  ],
])('ведёт с %s на выход в Authelia и возвращает обратно', (hostname, expected) => {
  expect(logoutUrl({ hostname, origin: `https://${hostname}` })).toBe(expected);
});

it.each(['localhost', 'shugraph.localhost', '127.0.0.1'])(
  'не ведёт на выход с %s, где нет Authelia',
  (hostname) => {
    expect(logoutUrl({ hostname, origin: `http://${hostname}:3000` })).toBeUndefined();
  }
);
