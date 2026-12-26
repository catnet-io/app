import type { inventory } from '../../wailsjs/go/models';

type Host = inventory.Host;
type Service = inventory.Service;

export type SortKey = 'ip' | 'name' | 'services' | 'vendor' | 'mac';
export type Sort = { key: SortKey; descending: boolean };

export type ServiceGroup = { service: Service; hosts: Host[] };

/** Orders IPv4 addresses by number, so that .9 comes before .10. */
export function compareIPs(a: string, b: string): number {
  const first = a.split('.').map(Number);
  const second = b.split('.').map(Number);
  for (let i = 0; i < 4; i++) {
    if (first[i] !== second[i]) return first[i] - second[i];
  }
  return 0;
}

export function isSensitive(host: Host): boolean {
  return host.services.some(service => service.sensitive);
}

export function serviceLabel(service: Service): string {
  return service.name || 'Unknown';
}

/** Keeps the hosts that contain every word of the search, in any field. */
export function filterHosts(hosts: Host[], search: string, onlySensitive: boolean): Host[] {
  const words = search.toLowerCase().split(/\s+/).filter(Boolean);
  return hosts.filter(host => {
    if (onlySensitive && !isSensitive(host)) return false;
    const fields = [host.ip, host.hostname, host.vendor, host.mac];
    for (const service of host.services) fields.push(String(service.port), service.name);
    const text = fields.join('\n').toLowerCase();
    return words.every(word => text.includes(word));
  });
}

/** Sorts a copy of the hosts. Empty values stay last in both directions. */
export function sortHosts(hosts: Host[], { key, descending }: Sort): Host[] {
  const direction = descending ? -1 : 1;
  return [...hosts].sort((a, b) => {
    const byIP = compareIPs(a.ip, b.ip);
    if (key === 'ip') return byIP * direction;
    if (key === 'services') return (a.services.length - b.services.length) * direction || byIP;
    const field = key === 'name' ? 'hostname' : key;
    if (!a[field] || !b[field]) return Number(!a[field]) - Number(!b[field]) || byIP;
    return a[field].localeCompare(b[field]) * direction || byIP;
  });
}

/** Lists each service with the hosts that offer it, sensitive ones first. */
export function groupByService(hosts: Host[]): ServiceGroup[] {
  const groups = new Map<number, ServiceGroup>();
  for (const host of [...hosts].sort((a, b) => compareIPs(a.ip, b.ip))) {
    for (const service of host.services) {
      const group = groups.get(service.port) ?? { service, hosts: [] };
      group.hosts.push(host);
      groups.set(service.port, group);
    }
  }
  return [...groups.values()].sort((a, b) =>
    Number(!a.service.sensitive) - Number(!b.service.sensitive) || a.service.port - b.service.port);
}

/** Returns the web address of a service, or undefined if it has none. */
export function webAddress(ip: string, port: number): string | undefined {
  switch (port) {
    case 80: return `http://${ip}`;
    case 443: return `https://${ip}`;
    case 8443: return `https://${ip}:${port}`;
    case 8080: case 9000: case 9090: return `http://${ip}:${port}`;
    default: return undefined;
  }
}
