import type { handlers } from '../../wailsjs/go/models';

type Props = {
  networks: handlers.Network[];
  target: string;
  onPick: (target: string) => void;
};

export function StartView({ networks, target, onPick }: Props) {
  return (
    <div className="start">
      <h1>Choose what to scan</h1>
      {networks.length > 0 ? (
        <>
          <p>This computer is connected to:</p>
          <div className="networks">
            {networks.map(network => (
              <button key={`${network.interface} ${network.cidr}`} aria-pressed={network.cidr === target} onClick={() => { onPick(network.cidr); }}>
                <strong>{network.cidr}</strong>
                <span>{network.interface}</span>
                <span>Your address: {network.ip}</span>
              </button>
            ))}
          </div>
        </>
      ) : (
        <p>No local network was found. You can still type a target.</p>
      )}
      <p>
        A target can also be one address (<code>192.168.1.20</code>) or a range (<code>192.168.1.10-50</code>).
      </p>
      <p>Scan only networks you are authorized to test.</p>
    </div>
  );
}
