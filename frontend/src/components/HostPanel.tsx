import { useState } from 'react';
import { Check, Copy, ExternalLink, X } from 'lucide-react';
import { CheckHost } from '../../wailsjs/go/main/App';
import type { handlers, inventory } from '../../wailsjs/go/models';
import { BrowserOpenURL, ClipboardSetText } from '../../wailsjs/runtime/runtime';
import { errorText, time } from '../lib/format';
import { serviceLabel, webAddress } from '../lib/hosts';

type Props = { host: inventory.Host; onClose: () => void };

export function HostPanel({ host, onClose }: Props) {
  const [checking, setChecking] = useState(false);
  const [check, setCheck] = useState<handlers.HostCheck | null>(null);
  const [error, setError] = useState('');

  const checkNow = async () => {
    setChecking(true);
    setError('');
    try {
      setCheck(await CheckHost(host.ip));
    } catch (problem) {
      setError(errorText(problem));
    }
    setChecking(false);
  };

  return (
    <aside aria-label={`Host ${host.ip}`}>
      <div className="panel-title">
        <h2>{host.hostname || host.ip}</h2>
        <button className="icon" aria-label="Close host" onClick={onClose}><X size={18} /></button>
      </div>
      <dl>
        <Field label="Address" value={host.ip} mono />
        <Field label="MAC" value={host.mac} mono />
        <Field label="Vendor" value={host.vendor} />
      </dl>

      <h3>Services</h3>
      <Services ip={host.ip} services={host.services} />

      <h3>Right now</h3>
      <p>Pings the host and tests all the common ports. The saved scan does not change.</p>
      <button onClick={() => { void checkNow(); }} disabled={checking}>{checking ? 'Checking' : 'Check now'}</button>
      <div role="status">
        {error && <p className="error">{error}</p>}
        {check && !checking && (
          <>
            <p>{time(check.time)}: {check.pings ? 'answers ping.' : 'does not answer ping.'}</p>
            <Services ip={host.ip} services={check.services} />
          </>
        )}
      </div>
    </aside>
  );
}

function Services({ ip, services }: { ip: string; services: inventory.Service[] }) {
  if (services.length === 0) return <p>No open port was found.</p>;
  return (
    <ul className="service-details">
      {services.map(service => {
        const address = webAddress(ip, service.port);
        return (
          <li key={service.port}>
            <span className="mono">{service.port}</span>
            <strong>{serviceLabel(service)}</strong>
            {address && <button className="link" onClick={() => { BrowserOpenURL(address); }}>Open <ExternalLink size={13} /></button>}
            {service.port === 22 && <CopyButton text={`ssh ${ip}`} label="Copy command" />}
            {service.sensitive && <p className="reason"><b aria-hidden="true">!</b> {service.sensitive}</p>}
          </li>
        );
      })}
    </ul>
  );
}

function Field({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div>
      <dt>{label}</dt>
      <dd className={mono && value ? 'mono' : undefined}>{value || <span className="none">Unknown</span>}</dd>
      {value && <CopyButton text={value} ariaLabel={`Copy ${label.toLowerCase()}`} />}
    </div>
  );
}

function CopyButton({ text, label, ariaLabel }: { text: string; label?: string; ariaLabel?: string }) {
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    if (!await ClipboardSetText(text)) return;
    setCopied(true);
    setTimeout(() => { setCopied(false); }, 1500);
  };
  const Icon = copied ? Check : Copy;
  return (
    <button className={label ? 'link' : 'icon'} aria-label={ariaLabel} title={ariaLabel} onClick={() => { void copy(); }}>
      {label && (copied ? 'Copied' : label)} <Icon size={label ? 13 : 15} />
    </button>
  );
}
