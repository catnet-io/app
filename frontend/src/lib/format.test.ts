import { expect, test } from 'bun:test';
import { count, day, duration, errorText } from './format';

test('count agrees with the number', () => {
  expect(count(1, 'host')).toBe('1 host');
  expect(count(0, 'host')).toBe('0 hosts');
  expect(count(65534, 'address', 'addresses')).toBe('65,534 addresses');
});

test('day names recent days', () => {
  const now = new Date(2026, 11, 26, 9);
  expect(day(new Date(2026, 11, 26, 1).toISOString(), now)).toBe('Today');
  expect(day(new Date(2026, 11, 25, 23).toISOString(), now)).toBe('Yesterday');
  expect(day(new Date(2026, 11, 3).toISOString(), now)).toBe('December 3');
  expect(day(new Date(2025, 11, 3).toISOString(), now)).toBe('December 3, 2025');
});

test('duration', () => {
  expect(duration('2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')).toBe('under 1 s');
  expect(duration('2026-01-01T00:00:00Z', '2026-01-01T00:01:05Z')).toBe('1 min 5 s');
});

test('errors from Go and from JavaScript read the same', () => {
  expect(errorText('scan not found')).toBe('Scan not found');
  expect(errorText(new Error('scan not found'))).toBe('Scan not found');
});

test('errors from the engine lose the repeated category', () => {
  expect(errorText('invalid input: invalid IP format')).toBe('Invalid IP format');
});
