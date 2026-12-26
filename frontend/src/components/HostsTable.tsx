import { useMemo, useRef, useState, type KeyboardEvent } from 'react';
import { ChevronDown, ChevronUp } from 'lucide-react';
import type { diff, inventory } from '../../wailsjs/go/models';
import { serviceLabel, sortHosts, type Sort, type SortKey } from '../lib/hosts';

const COLUMNS: { key: SortKey; label: string; optional?: boolean }[] = [
  { key: 'ip', label: 'Address' },
  { key: 'name', label: 'Name' },
  { key: 'services', label: 'Services' },
  { key: 'vendor', label: 'Vendor', optional: true },
  { key: 'mac', label: 'MAC', optional: true },
];

type Props = {
  hosts: inventory.Host[];
  changes: diff.Change[];
  ownIPs: string[];
  /** Hides the columns that the side panel already shows. */
  compact: boolean;
  selectedIP: string | null;
  onSelect: (ip: string) => void;
  empty: string;
};

export function HostsTable({ hosts, changes, ownIPs, compact, selectedIP, onSelect, empty }: Props) {
  const [sort, setSort] = useState<Sort>({ key: 'ip', descending: false });
  const body = useRef<HTMLTableSectionElement>(null);
  const sorted = useMemo(() => sortHosts(hosts, sort), [hosts, sort]);
  const statusByIP = useMemo(() => new Map(changes.map(change => [change.host.ip, change.status])), [changes]);
  const columns = COLUMNS.filter(column => !compact || !column.optional);

  if (hosts.length === 0) return <p className="empty">{empty}</p>;

  const sortBy = (key: SortKey) => { setSort(current => ({ key, descending: current.key === key && !current.descending })); };

  const onKeyDown = (event: KeyboardEvent, host: inventory.Host, index: number) => {
    const step = Number(event.key === 'ArrowDown') - Number(event.key === 'ArrowUp');
    const next = sorted.find((_, position) => position === index + step);
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      onSelect(host.ip);
    } else if (step && next) {
      event.preventDefault();
      onSelect(next.ip);
      (body.current?.rows[index + step] as HTMLElement | undefined)?.focus();
    }
  };

  // Tab enters the table once. The arrow keys move between rows.
  const focusable = Math.max(0, sorted.findIndex(host => host.ip === selectedIP));

  return (
    <table className={compact ? 'hosts compact' : 'hosts'}>
      <thead>
        <tr>
          {columns.map(({ key, label }) => (
            <th key={key} aria-sort={sort.key !== key ? undefined : sort.descending ? 'descending' : 'ascending'}>
              <button onClick={() => { sortBy(key); }}>
                {label}
                {sort.key === key && (sort.descending ? <ChevronDown size={14} /> : <ChevronUp size={14} />)}
              </button>
            </th>
          ))}
        </tr>
      </thead>
      <tbody ref={body}>
        {sorted.map((host, index) => {
          const status = statusByIP.get(host.ip);
          return (
            <tr
              key={host.ip}
              tabIndex={index === focusable ? 0 : -1}
              aria-selected={host.ip === selectedIP}
              onClick={() => { onSelect(host.ip); }}
              onKeyDown={event => { onKeyDown(event, host, index); }}
            >
              <td className="mono address">{host.ip}</td>
              <td className="name" title={host.hostname}>
                {host.hostname || <span className="none">No name</span>}
                {ownIPs.includes(host.ip) && <span className="own">This computer</span>}
                {status && <span className="change">{status === 'new' ? 'New' : 'Changed'}</span>}
              </td>
              <td><ServiceList services={host.services} /></td>
              {!compact && <td className="vendor">{host.vendor || <span className="none">Unknown</span>}</td>}
              {!compact && <td className="mono">{host.mac || <span className="none">Unknown</span>}</td>}
            </tr>
          );
        })}
      </tbody>
    </table>
  );
}

function ServiceList({ services }: { services: inventory.Service[] }) {
  if (services.length === 0) return <span className="none">None found</span>;
  return (
    <span className="services">
      {services.map(service => (
        <span key={service.port} className={service.sensitive ? 'service sensitive' : 'service'} title={service.sensitive || undefined}>
          {service.sensitive && <span aria-label="Sensitive">!</span>}
          {serviceLabel(service)} <span className="mono">{service.port}</span>
        </span>
      ))}
    </span>
  );
}
