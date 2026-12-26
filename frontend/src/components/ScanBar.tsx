import { useEffect, useState, type FormEvent } from 'react';
import { ChevronDown } from 'lucide-react';
import { CountTargets } from '../../wailsjs/go/main/App';
import type { handlers } from '../../wailsjs/go/models';
import type { LiveScan, ScanRequest } from '../App';
import logo from '../assets/logo.png';
import { count, errorText } from '../lib/format';
import { parsePorts } from '../lib/ports';

type PortChoice = 'quick' | 'common' | 'custom';
type TargetCheck = { target: string; total: number; error: string };

const CHOICE_KEY = 'catnet.ports.choice';
const CUSTOM_KEY = 'catnet.ports.custom';

function savedChoice(): PortChoice {
  const saved = localStorage.getItem(CHOICE_KEY);
  return saved === 'quick' || saved === 'custom' ? saved : 'common';
}

type Props = {
  target: string;
  onTargetChange: (target: string) => void;
  portLists: handlers.PortLists;
  live: LiveScan | null;
  onStart: (request: ScanRequest) => void;
  onStop: () => void;
};

export function ScanBar({ target, onTargetChange, portLists, live, onStart, onStop }: Props) {
  const [choice, setChoice] = useState<PortChoice>(savedChoice);
  const [custom, setCustom] = useState(() => localStorage.getItem(CUSTOM_KEY) ?? '');
  const [check, setCheck] = useState<TargetCheck>({ target: '', total: 0, error: '' });

  useEffect(() => {
    if (!target.trim()) return;
    let current = true;
    CountTargets(target).then(
      total => { if (current) setCheck({ target, total, error: '' }); },
      error => { if (current) setCheck({ target, total: 0, error: errorText(error) }); },
    );
    return () => { current = false; };
  }, [target]);

  let ports: number[] = [];
  let portsError = '';
  if (choice === 'custom') {
    try {
      ports = parsePorts(custom);
    } catch (error) {
      portsError = errorText(error);
    }
  } else {
    ports = choice === 'quick' ? portLists.quick : portLists.common;
  }

  const checked = check.target === target && target.trim() !== '';
  const targetError = checked ? check.error : '';
  const ready = checked && !targetError && !portsError && ports.length > 0;

  const choose = (value: PortChoice) => {
    setChoice(value);
    localStorage.setItem(CHOICE_KEY, value);
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (live || !ready) return;
    localStorage.setItem(CUSTOM_KEY, custom);
    onStart({ target: target.trim(), ports, total: check.total });
  };

  return (
    <header>
      <div className="brand">
        <img src={logo} alt="" width={30} height={30} />
        CatNet
      </div>
      <form className="scan-bar" onSubmit={submit}>
        <div className={`target ${targetError ? 'invalid' : ''}`}>
          <label htmlFor="target">Target</label>
          <input
            id="target"
            value={target}
            onChange={event => { onTargetChange(event.target.value); }}
            disabled={live !== null}
            placeholder="192.168.1.0/24"
            spellCheck={false}
            autoComplete="off"
            autoFocus
            aria-invalid={targetError !== ''}
            aria-describedby="target-note"
          />
          <span id="target-note" title={targetError}>
            {targetError || (checked && count(check.total, 'address', 'addresses'))}
          </span>
        </div>
        <label className="sr-only" htmlFor="ports">Ports</label>
        <div className="ports">
          <select id="ports" value={choice} onChange={event => { choose(event.target.value as PortChoice); }} disabled={live !== null}>
            <option value="quick">Quick, {count(portLists.quick.length, 'port')}</option>
            <option value="common">Common, {count(portLists.common.length, 'port')}</option>
            <option value="custom">Custom ports</option>
          </select>
          <ChevronDown size={16} aria-hidden="true" />
        </div>
        {choice === 'custom' && (
          <input
            className={`custom-ports ${custom && portsError ? 'invalid' : ''}`}
            value={custom}
            onChange={event => { setCustom(event.target.value); }}
            disabled={live !== null}
            placeholder="22, 80, 8000-8100"
            aria-label="Custom ports"
            aria-invalid={portsError !== ''}
            title={portsError}
            spellCheck={false}
          />
        )}
        {live
          ? <button key="stop" type="button" className="stop" onClick={onStop} disabled={live.stopping}>{live.stopping ? 'Stopping' : 'Stop'}</button>
          : <button key="scan" type="submit" className="primary" disabled={!ready}>Scan</button>}
      </form>
      {live && (
        <div
          className="progress"
          role="progressbar"
          aria-label="Scan progress"
          aria-valuemin={0}
          aria-valuemax={live.total}
          aria-valuenow={live.scanned}
        >
          <div style={{ transform: `scaleX(${live.scanned / live.total})` }} />
        </div>
      )}
    </header>
  );
}
