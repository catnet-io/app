import { Plus } from 'lucide-react';
import type { store } from '../../wailsjs/go/models';
import type { LiveScan } from '../App';
import { count, day, time } from '../lib/format';

type Props = {
  scans: store.ScanSummary[];
  live: LiveScan | null;
  openID: number | undefined;
  showingLive: boolean;
  showingStart: boolean;
  onOpen: (id: number) => void;
  onOpenLive: () => void;
  onNew: () => void;
};

export function History({ scans, live, openID, showingLive, showingStart, onOpen, onOpenLive, onNew }: Props) {
  const days = new Map<string, store.ScanSummary[]>();
  for (const scan of scans) {
    const name = day(scan.start_time);
    days.set(name, [...(days.get(name) ?? []), scan]);
  }

  return (
    <nav aria-label="Scans">
      {live ? (
        <button className="entry" aria-current={showingLive || undefined} onClick={onOpenLive}>
          <strong>{live.target}</strong>
          <span>Scanning, {count(live.hosts.length, 'host')} so far</span>
        </button>
      ) : (
        <button className="new" aria-current={showingStart || undefined} onClick={onNew}><Plus size={16} /> New scan</button>
      )}
      <div className="days">
        {[...days].map(([name, dayScans]) => (
          <section key={name}>
            <h2>{name}</h2>
            {dayScans.map(scan => (
              <button key={scan.id} className="entry" aria-current={scan.id === openID || undefined} onClick={() => { onOpen(scan.id); }}>
                <strong title={scan.target}>{scan.target}</strong>
                <span>{time(scan.start_time)}, {count(scan.alive_hosts, 'host')}{scan.scanned_hosts < scan.total_hosts && ', stopped'}</span>
              </button>
            ))}
          </section>
        ))}
        {scans.length === 0 && <p>Your scans will be listed here. They stay on this computer.</p>}
      </div>
    </nav>
  );
}
