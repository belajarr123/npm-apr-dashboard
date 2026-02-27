import { StatsCard } from './StatsCard';
import type { Stats } from '../../types';

interface Props {
  stats: Stats;
}

/** Format milliseconds ke string readable: "42ms" atau "1.2s" */
function fmtMs(ms: number): string {
  if (ms <= 0) return '0ms';
  if (ms >= 1000) return `${(ms / 1000).toFixed(1)}s`;
  return `${Math.round(ms)}ms`;
}

/** Format Gbps ke string readable: "2.4Gb" (sesuai screenshot) */
function fmtGbps(gbps: number): string {
  if (gbps <= 0) return '0Gb';
  if (gbps < 1) return `${(gbps * 1000).toFixed(0)}Mb`;
  return `${gbps.toFixed(1)}Gb`;
}

export function StatsGrid({ stats }: Props) {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>

      {/* ── Row 1: Main KPIs ── */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: '1rem' }}>
        <StatsCard
          title="Total Events"
          value={stats.totalEvents}
          icon="📊"
          delta="+12.4% dari kemarin"
          deltaPositive={true}
          accentColor="#00d9ff"
          href="/events/detail"
        />
        <StatsCard
          title="Total Threats"
          value={stats.totalThreats}
          icon="⚠️"
          delta="-8.2% dari kemarin"
          deltaPositive={true}   // turun = ancaman berkurang = positif
          accentColor="#ffaa00"
          href="/threats/detail"
        />
        <StatsCard
          title="Unique IPs"
          value={stats.uniqueIps}
          icon="🌐"
          delta="+5.7% dari kemarin"
          deltaPositive={undefined}  // netral (biru)
          accentColor="#00d9ff"
          href="/network/unique-ips"
        />
        <StatsCard
          title="Events / Hour"
          value={Math.round(stats.eventsPerHour)}
          icon="⚡"
          delta="+3.1% dari rata-rata"
          deltaPositive={undefined}  // netral
          accentColor="#7b2ff7"
          href="/monitoring/events-hour"
        />
      </div>

      {/* ── Row 2: Operational Metrics ── */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: '1rem' }}>
        <StatsCard
          title="Critical Incidents"
          value={stats.criticalIncidents}
          icon="🚨"
          delta="-4 dari kemarin"
          deltaPositive={true}   // turun = lebih baik
          accentColor="#ff3860"
          href="/incidents/detail"
        />
        <StatsCard
          title="Blocked IPs"
          value={stats.blockedIps}
          icon="🚫"
          delta="+47 baru ditambahkan"
          deltaPositive={undefined}  // netral (informatif)
          accentColor="#7b2ff7"
          href="/network/blocked-ips"
        />
        <StatsCard
          title="Avg Response Time"
          value={fmtMs(stats.avgResponseTimeMs)}
          icon="⏱"
          delta="+8ms dari baseline"
          deltaPositive={false}   // naik = lebih lambat = negatif
          accentColor="#00d9ff"
          href="/performance/response-time"
        />
        <StatsCard
          title="Network Throughput"
          value={fmtGbps(stats.networkThroughputGbps)}
          icon="📶"
          delta={`Peak: ${fmtGbps(stats.networkThroughputGbps * 1.35)}`}
          deltaPositive={undefined}  // netral (informatif)
          accentColor="#00ff88"
          href="/network/throughput"
        />
      </div>

    </div>
  );
}
