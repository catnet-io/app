import { expect, test } from 'bun:test';
import { parsePorts } from './ports';

test('reads ports and ranges, without repeating', () => {
  expect(parsePorts('443, 80 8000-8002;80')).toEqual([80, 443, 8000, 8001, 8002]);
});

test.each(['', '0', '70000', 'ssh', '90-80', '1-', '-5'])('rejects %p', text => {
  expect(() => parsePorts(text)).toThrow();
});
