const LAST_PORT = 65535;

/**
 * Reads a list such as "22, 80, 8000-8100". Throws an error that explains the
 * problem when the list is not valid.
 */
export function parsePorts(text: string): number[] {
  const ports = new Set<number>();
  for (const part of text.split(/[\s,;]+/).filter(Boolean)) {
    const match = /^(\d+)(?:-(\d+))?$/.exec(part);
    if (!match) throw new Error(`"${part}" is not a port or a range.`);
    const first = Number(match[1]);
    const last = Number(match[2] ?? match[1]);
    if (first < 1 || last > LAST_PORT) throw new Error(`Ports go from 1 to ${LAST_PORT}.`);
    if (first > last) throw new Error(`The range "${part}" is backwards.`);
    for (let port = first; port <= last; port++) ports.add(port);
  }
  if (ports.size === 0) throw new Error('Type at least one port.');
  return [...ports].sort((a, b) => a - b);
}
