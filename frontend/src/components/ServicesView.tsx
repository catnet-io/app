import { serviceLabel, type ServiceGroup } from '../lib/hosts';
import { count } from '../lib/format';

type Props = { groups: ServiceGroup[]; onShowHost: (ip: string) => void; empty: string };

export function ServicesView({ groups, onShowHost, empty }: Props) {
  if (groups.length === 0) return <p className="empty">{empty}</p>;
  return (
    <table>
      <thead>
        <tr><th>Service</th><th>Port</th><th>Hosts</th></tr>
      </thead>
      <tbody>
        {groups.map(({ service, hosts }) => (
          <tr key={service.port}>
            <td className="service-name">
              <strong>{service.sensitive && <b className="mark" aria-label="Sensitive">! </b>}{serviceLabel(service)}</strong>
              {service.sensitive && <p className="reason">{service.sensitive}</p>}
            </td>
            <td className="mono">{service.port}</td>
            <td>
              <span className="host-count">{count(hosts.length, 'host')}</span>
              <span className="host-links">
                {hosts.map(host => (
                  <button key={host.ip} className="link" title={host.ip} onClick={() => { onShowHost(host.ip); }}>
                    {host.hostname || <span className="mono">{host.ip}</span>}
                  </button>
                ))}
              </span>
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
