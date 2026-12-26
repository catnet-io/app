import { describe, expect, test } from 'bun:test';
import { compareIPs, filterHosts, groupByService, sortHosts, webAddress } from './hosts';

const ssh = { port: 22, name: 'SSH', sensitive: '' };
const http = { port: 80, name: 'HTTP', sensitive: '' };
const telnet = { port: 23, name: 'Telnet', sensitive: 'Not encrypted.' };

const router = { ip: '10.0.0.1', hostname: 'router', mac: '00:00:0C:01:02:03', vendor: 'Cisco', services: [telnet, http] };
const nas = { ip: '10.0.0.10', hostname: 'nas', mac: '', vendor: '', services: [ssh, http] };
const silent = { ip: '10.0.0.9', hostname: '', mac: '', vendor: '', services: [] };
const hosts = [nas, router, silent];

const ips = (list: { ip: string }[]) => list.map(host => host.ip);

test('addresses are ordered by number', () => {
  expect(['10.0.0.10', '10.0.0.9', '9.1.1.1'].sort(compareIPs)).toEqual(['9.1.1.1', '10.0.0.9', '10.0.0.10']);
});

describe('filterHosts', () => {
  test('finds by name, vendor, service, and port', () => {
    expect(ips(filterHosts(hosts, 'NAS', false))).toEqual([nas.ip]);
    expect(ips(filterHosts(hosts, 'cisco', false))).toEqual([router.ip]);
    expect(ips(filterHosts(hosts, 'http', false))).toEqual([nas.ip, router.ip]);
    expect(ips(filterHosts(hosts, '22', false))).toEqual([nas.ip]);
  });
  test('needs every word', () => {
    expect(ips(filterHosts(hosts, 'http ssh', false))).toEqual([nas.ip]);
  });
  test('can keep only sensitive hosts', () => {
    expect(ips(filterHosts(hosts, '', true))).toEqual([router.ip]);
  });
});

describe('sortHosts', () => {
  test('does not change the original', () => {
    sortHosts(hosts, { key: 'ip', descending: false });
    expect(hosts[0]).toBe(nas);
  });
  test('keeps empty names last in both directions', () => {
    expect(ips(sortHosts(hosts, { key: 'name', descending: false }))).toEqual([nas.ip, router.ip, silent.ip]);
    expect(ips(sortHosts(hosts, { key: 'name', descending: true }))).toEqual([router.ip, nas.ip, silent.ip]);
  });
  test('breaks ties by address', () => {
    expect(ips(sortHosts(hosts, { key: 'services', descending: true }))).toEqual([router.ip, nas.ip, silent.ip]);
  });
});

test('services are grouped with sensitive ones first', () => {
  const groups = groupByService(hosts);
  expect(groups.map(group => group.service.port)).toEqual([23, 22, 80]);
  expect(ips(groups[2].hosts)).toEqual([router.ip, nas.ip]);
});

test('only web services have an address to open', () => {
  expect(webAddress('10.0.0.1', 443)).toBe('https://10.0.0.1');
  expect(webAddress('10.0.0.1', 8080)).toBe('http://10.0.0.1:8080');
  expect(webAddress('10.0.0.1', 22)).toBeUndefined();
});
