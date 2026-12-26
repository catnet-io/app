import { useDeferredValue, useEffect, useMemo, useRef, useState } from 'react';
import { Search, Trash2 } from 'lucide-react';
import type { handlers } from '../../wailsjs/go/models';
import type { LiveScan } from '../App';
import { count, dateTime, duration } from '../lib/format';
import { filterHosts, groupByService, isSensitive } from '../lib/hosts';
import { ChangesView } from './ChangesView';
import { HostPanel } from './HostPanel';
import { HostsTable } from './HostsTable';
import { ServicesView } from './ServicesView';

type Tab = 'hosts' | 'services' | 'changes';

type Props = { ownIPs: string[] } & (
  | { live: LiveScan; details?: undefined; onExport?: undefined; onDelete?: undefined }
  | { live?: undefined; details: handlers.ScanDetails; onExport: (format: 'csv' | 'json') => void; onDelete?: () => void }
);

export function ScanView({ ownIPs, live, details, onExport, onDelete }: Props) {
  const [tab, setTab] = useState<Tab>('hosts');
  const [search, setSearch] = useState('');
  const [onlySensitive, setOnlySensitive] = useState(false);
  const [selectedIP, setSelectedIP] = useState<string | null>(null);
  const searchBox = useRef<HTMLInputElement>(null);
  const deleteDialog = useRef<HTMLDialogElement>(null);

  // A large scan can deliver many hosts per second. Typing must stay fluid.
  const hosts = useDeferredValue(live?.hosts ?? details?.hosts ?? []);
  const visible = useMemo(() => filterHosts(hosts, search, onlySensitive), [hosts, search, onlySensitive]);
  const groups = useMemo(() => groupByService(visible), [visible]);
  const serviceCount = useMemo(() => groupByService(hosts).length, [hosts]);
  const sensitiveCount = useMemo(() => hosts.filter(isSensitive).length, [hosts]);
  const changes = details?.changes ?? [];
  const comparedTo = details?.compared_to;
  const selected = hosts.find(host => host.ip === selectedIP);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const typing = event.target instanceof Element && event.target.matches('input, select');
      if (event.key === '/' && !typing) {
        event.preventDefault();
        searchBox.current?.focus();
      }
      if (event.key === 'Escape' && !deleteDialog.current?.open) setSelectedIP(null);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => { window.removeEventListener('keydown', onKeyDown); };
  }, []);

  const showHost = (ip: string) => {
    setSelectedIP(ip);
    setTab('hosts');
  };

  const tabs: { id: Tab; label: string; count: number }[] = [
    { id: 'hosts', label: 'Hosts', count: hosts.length },
    { id: 'services', label: 'Services', count: serviceCount },
  ];
  if (comparedTo) tabs.push({ id: 'changes', label: 'Changes', count: changes.length });

  return (
    <div className="scan">
      <div className="scan-title">
        <div>
          <h1>{hosts.length === 0 ? (live ? 'No hosts yet' : 'No hosts') : count(hosts.length, 'host')} on <span className="mono">{live?.target ?? details?.summary.target}</span></h1>
          <p>{live ? `${live.scanned.toLocaleString('en')} of ${count(live.total, 'address', 'addresses')} tested` : <Facts summary={details.summary} />}</p>
        </div>
        {details && (
          <div className="actions">
            <button onClick={() => { onExport('csv'); }}>Export CSV</button>
            <button onClick={() => { onExport('json'); }}>Export JSON</button>
            {onDelete && (
              <button className="icon" aria-label="Delete scan" title="Delete scan" onClick={() => deleteDialog.current?.showModal()}>
                <Trash2 size={16} />
              </button>
            )}
          </div>
        )}
      </div>

      <div className="toolbar">
        <div role="tablist" aria-label="Results">
          {tabs.map(({ id, label, count: total }) => (
            <button key={id} role="tab" aria-selected={tab === id} onClick={() => { setTab(id); }}>
              {label} <span>{total}</span>
            </button>
          ))}
        </div>
        {tab !== 'changes' && (
          <>
            {sensitiveCount > 0 && (
              <button className="sensitive-filter" aria-pressed={onlySensitive} onClick={() => { setOnlySensitive(!onlySensitive); }}>
                <span aria-hidden="true">!</span> {count(sensitiveCount, 'host')} with sensitive services
              </button>
            )}
            <label className="search">
              <Search size={15} aria-hidden="true" />
              <input
                ref={searchBox}
                type="search"
                value={search}
                onChange={event => { setSearch(event.target.value); }}
                placeholder="Name, address, service, vendor"
                aria-label="Filter results"
                spellCheck={false}
              />
            </label>
          </>
        )}
      </div>

      <div className="results">
        <div className="scroll" role="tabpanel" aria-label={tab}>
          {tab === 'hosts' && (
            <HostsTable
              hosts={visible}
              changes={changes}
              ownIPs={ownIPs}
              compact={selected !== undefined}
              selectedIP={selectedIP}
              onSelect={setSelectedIP}
              empty={emptyText(live !== undefined, hosts.length)}
            />
          )}
          {tab === 'services' && <ServicesView groups={groups} onShowHost={showHost} empty={hosts.length === 0 ? emptyText(live !== undefined, 0) : 'No open port was found on these hosts.'} />}
          {tab === 'changes' && comparedTo && (
            <ChangesView changes={changes} comparedTo={comparedTo} summary={details.summary} onShowHost={showHost} />
          )}
        </div>
        {tab === 'hosts' && selected && <HostPanel key={selected.ip} host={selected} onClose={() => { setSelectedIP(null); }} />}
      </div>

      {onDelete && (
        <dialog ref={deleteDialog} aria-labelledby="delete-title">
          <h2 id="delete-title">Delete this scan?</h2>
          <p>It leaves the history of this computer and cannot be recovered.</p>
          <div className="actions">
            <button onClick={() => deleteDialog.current?.close()}>Cancel</button>
            <button className="danger" onClick={onDelete}>Delete scan</button>
          </div>
        </dialog>
      )}
    </div>
  );
}

function Facts({ summary }: { summary: handlers.ScanDetails['summary'] }) {
  const stopped = summary.scanned_hosts < summary.total_hosts;
  const tested = stopped
    ? `Stopped after ${summary.scanned_hosts.toLocaleString('en')} of ${count(summary.total_hosts, 'address', 'addresses')}`
    : `${count(summary.total_hosts, 'address', 'addresses')} tested`;
  const ports = summary.ports.length > 0 ? `, ${count(summary.ports.length, 'port')} each` : '';
  return <>{tested}{ports}, in {duration(summary.start_time, summary.end_time)}. {dateTime(summary.start_time)}</>;
}

function emptyText(scanning: boolean, total: number): string {
  if (total > 0) return 'No host matches the filter.';
  if (scanning) return 'Hosts appear here as they answer.';
  return 'No host answered. Check the target, and that a firewall is not blocking the scan.';
}
