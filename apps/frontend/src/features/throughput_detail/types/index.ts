// types/index.ts — ThroughputDetail module types

export interface ThroughputDetailRequest {
  time_range?:     string;  // "24h" | "7d" | "30d"
  search?:         string;  // free-text: src/dst IP, interface
  interface?:      string;  // "eth0" | "eth1" | "eth2" | "bond0" | ""
  protocol?:       string;  // "tcp" | "udp" | "icmp" | ""
  direction?:      string;  // "inbound" | "outbound" | "both" | ""
  threshold_mbps?: number;  // minimum Mbps filter, 0 = no filter
  page?:           number;
  page_size?:      number;
}

export interface ThroughputFlow {
  id: string;
  timestamp: string;

  // Interface / sensor
  interface:      string;   // "eth0 (SPAN-Core)"
  interface_raw:  string;   // "eth0"
  sensor_name?:   string;

  // Network
  src_ip:    string;
  src_port:  number;
  dest_ip:   string;
  dest_port: number;
  protocol:  string;   // "TCP/443"
  transport: string;   // "tcp"

  // Throughput
  bytes_in:    number;
  bytes_out:   number;
  mbps_in:     number;
  mbps_out:    number;
  packets_in:  number;
  packets_out: number;
  duration_ms: number;

  // Flow state
  flow_state:    string;   // "established" | "closed" | "reset" | ...
  missed_bytes?: number;

  // Enrichment
  src_country?:     string;
  src_country_iso?: string;
  src_asn?:         string;
  dest_country?:    string;
  community_id?:    string;

  // Anomaly
  is_high_traffic: boolean;
  traffic_level:   TrafficLevel;   // "critical" | "warning" | "normal"
}

export interface ThroughputDetailResponse {
  total:           number;
  page:            number;
  page_size:       number;
  total_pages:     number;
  took_ms:         number;
  time_range:      string;
  // Summary metrics
  current_gbps:    number;
  peak_gbps:       number;
  total_bytes_in:  number;
  total_bytes_out: number;
  flows:           ThroughputFlow[];
}

// ─── Type aliases ─────────────────────────────────────────────

export type TrafficLevel = 'critical' | 'warning' | 'normal';

// ─── UI Filter Options ─────────────────────────────────────────

export const TIME_RANGE_OPTIONS = [
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d',  label: 'Last 7 days'   },
  { value: '30d', label: 'Last 30 days'  },
];

export const INTERFACE_OPTIONS = [
  { value: '',      label: 'All Interfaces'    },
  { value: 'eth0',  label: 'eth0 (SPAN-Core)'  },
  { value: 'eth1',  label: 'eth1 (SPAN-DMZ)'   },
  { value: 'eth2',  label: 'eth2 (WAN Uplink)' },
  { value: 'bond0', label: 'bond0 (LAG)'       },
];

export const PROTOCOL_OPTIONS = [
  { value: '',     label: 'All Protocols' },
  { value: 'tcp',  label: 'TCP'           },
  { value: 'udp',  label: 'UDP'           },
  { value: 'icmp', label: 'ICMP'          },
];

export const DIRECTION_OPTIONS = [
  { value: '',         label: 'Both Directions' },
  { value: 'inbound',  label: 'Inbound'         },
  { value: 'outbound', label: 'Outbound'         },
];

export const THRESHOLD_OPTIONS = [
  { value: 0,    label: 'All Traffic'   },
  { value: 100,  label: '≥ 100 Mbps'   },
  { value: 400,  label: '≥ 400 Mbps'   },
  { value: 800,  label: '≥ 800 Mbps'   },
  { value: 1000, label: '≥ 1 Gbps'     },
];

// ─── CSS helpers ──────────────────────────────────────────────

// Warna Mbps nilai: sesuai widget mockup — merah ≥ 800, kuning ≥ 400, normal
export function getMbpsColor(mbps: number): string {
  if (mbps >= 800) return '#ef4444';   // merah (critical)
  if (mbps >= 400) return '#eab308';   // kuning (warning)
  return '#c8d6e5';                    // default
}

export function getMbpsWeight(mbps: number): string {
  return mbps >= 400 ? '600' : '400';
}

// Flow state badge
export const FLOW_STATE_CLASS: Record<string, string> = {
  'established': 'b-allow',
  'closed':      'b-mon',
  'reset':       'b-crit',
  'rejected':    'b-high',
  'syn-sent':    'b-info',
  'closing':     'b-quar',
  'other':       'b-mon',
  'unknown':     'b-mon',
};

export function getFlowStateClass(state: string): string {
  return FLOW_STATE_CLASS[state] ?? 'b-mon';
}

// ─── Byte formatting ───────────────────────────────────────────

export function fmtBytes(b: number): string {
  if (b < 1024)               return `${b} B`;
  if (b < 1024 * 1024)        return `${(b / 1024).toFixed(1)} KB`;
  if (b < 1024 ** 3)          return `${(b / 1024 ** 2).toFixed(2)} MB`;
  return `${(b / 1024 ** 3).toFixed(2)} GB`;
}

export function fmtMbps(mbps: number): string {
  if (mbps >= 1000) return `${(mbps / 1000).toFixed(2)} Gbps`;
  return `${mbps} Mbps`;
}
