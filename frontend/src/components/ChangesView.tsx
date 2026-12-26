import type { diff, inventory, store } from '../../wailsjs/go/models';
import { dateTime } from '../lib/format';
import { serviceLabel } from '../lib/hosts';

const LABELS: Record<string, string> = { new: 'New', gone: 'Gone', changed: 'Changed' };

type Props = {
  changes: diff.Change[];
  comparedTo: store.ScanSummary;
  summary: store.ScanSummary;
  onShowHost: (ip: string) => void;
};

export function ChangesView({ changes, comparedTo, summary, onShowHost }: Props) {
  const samePorts = comparedTo.ports.join() === summary.ports.join();
  return (
    <>
      <p className="note">
        Compared with {dateTime(comparedTo.start_time)}, the previous complete scan of this target.
        {!samePorts && ' The two scans tested different ports, so only the ports they share are compared.'}
        {summary.scanned_hosts < summary.total_hosts && ' This scan was stopped, so hosts that left are not listed.'}
      </p>
      {changes.length === 0 ? <p className="empty">Nothing changed.</p> : (
        <table>
          <thead>
            <tr><th>Change</th><th>Address</th><th>Name</th><th>What happened</th></tr>
          </thead>
          <tbody>
            {changes.map(change => (
              <tr key={change.host.ip}>
                <td><span className={change.status === 'gone' ? 'change gone' : 'change'}>{LABELS[change.status]}</span></td>
                <td className="mono address">
                  {change.status === 'gone'
                    ? change.host.ip
                    : <button className="link" onClick={() => { onShowHost(change.host.ip); }}>{change.host.ip}</button>}
                </td>
                <td>{change.host.hostname || <span className="none">No name</span>}</td>
                <td>{describe(change)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}

function describe(change: diff.Change): string {
  if (change.status === 'gone') return 'Did not answer this time.';
  if (change.status === 'new') {
    return change.host.services.length > 0
      ? `Answers now, with ${names(change.host.services)}.`
      : 'Answers now, with no open port found.';
  }
  const parts = [];
  if (change.opened.length > 0) parts.push(`Opened ${names(change.opened)}.`);
  if (change.closed.length > 0) parts.push(`Closed ${names(change.closed)}.`);
  return parts.join(' ');
}

function names(services: inventory.Service[]): string {
  return services.map(service => `${serviceLabel(service)} ${service.port}`).join(', ');
}
