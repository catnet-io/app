import { useCallback, useEffect, useState } from 'react';
import { X } from 'lucide-react';
import { DeleteScan, ExportScan, GetNetworks, GetPortLists, GetScan, GetScans, StartScan, StopScan } from '../wailsjs/go/main/App';
import type { handlers, inventory, store } from '../wailsjs/go/models';
import { EventsOn } from '../wailsjs/runtime/runtime';
import { History } from './components/History';
import { ScanBar } from './components/ScanBar';
import { ScanView } from './components/ScanView';
import { StartView } from './components/StartView';
import { errorText } from './lib/format';

/** The scan that is running, with what it found so far. */
export type LiveScan = {
  target: string;
  total: number;
  scanned: number;
  hosts: inventory.Host[];
  stopping: boolean;
};

export type ScanRequest = { target: string; ports: number[]; total: number };

type View = 'start' | 'live' | handlers.ScanDetails;

type Message = { kind: 'error' | 'info'; text: string };

export default function App() {
  const [networks, setNetworks] = useState<handlers.Network[]>([]);
  const [portLists, setPortLists] = useState<handlers.PortLists>({ quick: [], common: [] });
  const [scans, setScans] = useState<store.ScanSummary[]>([]);
  const [target, setTarget] = useState('');
  const [live, setLive] = useState<LiveScan | null>(null);
  const [view, setView] = useState<View>('start');
  const [message, setMessage] = useState<Message | null>(null);

  const fail = useCallback((error: unknown) => { setMessage({ kind: 'error', text: errorText(error) }); }, []);

  const refreshHistory = useCallback(async () => {
    try {
      setScans(await GetScans());
    } catch (error) {
      fail(error);
    }
  }, [fail]);

  useEffect(() => {
    void refreshHistory();
    GetPortLists().then(setPortLists, fail);
    GetNetworks().then(found => {
      setNetworks(found);
      if (found.length > 0) setTarget(current => current || found[0].cidr);
    }, fail);
  }, [refreshHistory, fail]);

  useEffect(() => {
    const update = (change: (scan: LiveScan) => LiveScan) => { setLive(scan => scan && change(scan)); };
    const unsubscribe = [
      EventsOn('scan_host', (host: inventory.Host) => { update(scan => ({ ...scan, hosts: [...scan.hosts, host] })); }),
      EventsOn('scan_progress', (scanned: number) => { update(scan => ({ ...scan, scanned })); }),
      EventsOn('scan_warning', (text: string) => { setMessage({ kind: 'info', text: errorText(text) }); }),
    ];
    return () => { unsubscribe.forEach(off => { off(); }); };
  }, []);

  const start = async (request: ScanRequest) => {
    setMessage(null);
    setTarget(request.target);
    setLive({ target: request.target, total: request.total, scanned: 0, hosts: [], stopping: false });
    setView('live');
    try {
      const details = await StartScan(request.target, request.ports);
      setView(current => (current === 'live' ? details : current));
    } catch (error) {
      setView(current => (current === 'live' ? 'start' : current));
      fail(error);
    }
    setLive(null);
    void refreshHistory();
  };

  const stop = () => {
    setLive(scan => scan && { ...scan, stopping: true });
    StopScan().catch(fail);
  };

  const open = async (id: number) => {
    try {
      const details = await GetScan(id);
      setView(details);
      setTarget(details.summary.target);
    } catch (error) {
      fail(error);
    }
  };

  const remove = async (id: number) => {
    try {
      await DeleteScan(id);
      setView(current => (typeof current === 'object' && current.summary.id === id ? 'start' : current));
    } catch (error) {
      fail(error);
    }
    void refreshHistory();
  };

  const exportScan = async (id: number, format: 'csv' | 'json') => {
    try {
      const path = await ExportScan(id, format);
      if (path) setMessage({ kind: 'info', text: `Saved to ${path}` });
    } catch (error) {
      fail(error);
    }
  };

  const ownIPs = networks.map(network => network.ip);
  const openID = typeof view === 'object' ? view.summary.id : undefined;

  return (
    <div className="app">
      <ScanBar
        target={target}
        onTargetChange={setTarget}
        portLists={portLists}
        live={live}
        onStart={request => { void start(request); }}
        onStop={stop}
      />
      <History
        scans={scans}
        live={live}
        openID={openID}
        showingLive={view === 'live'}
        showingStart={view === 'start'}
        onOpen={id => { void open(id); }}
        onOpenLive={() => { setView('live'); }}
        onNew={() => { setView('start'); }}
      />
      <main>
        {message && (
          <div className={`message ${message.kind}`} role={message.kind === 'error' ? 'alert' : 'status'}>
            <span>{message.text}</span>
            <button className="icon" aria-label="Dismiss message" onClick={() => { setMessage(null); }}><X size={16} /></button>
          </div>
        )}
        {view === 'start' && <StartView networks={networks} target={target} onPick={setTarget} />}
        {view === 'live' && live && <ScanView key="live" ownIPs={ownIPs} live={live} />}
        {typeof view === 'object' && (
          <ScanView
            key={openID}
            ownIPs={ownIPs}
            details={view}
            onExport={format => { void exportScan(view.summary.id, format); }}
            onDelete={view.summary.id > 0 ? () => { void remove(view.summary.id); } : undefined}
          />
        )}
      </main>
    </div>
  );
}
