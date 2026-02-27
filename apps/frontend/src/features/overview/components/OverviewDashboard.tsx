import { useOverviewData } from '../hooks/useOverviewData';
import { StatsGrid } from './StatsGrid/StatsGrid';
import { ThreatTimelineChart } from './Charts/ThreatTimelineChart';
import { ThreatCategoriesChart } from './Charts/ThreatCategoriesChart';
import { TopCountriesChart } from './Charts/TopCountriesChart';
import { ProtocolDistributionChart } from './Charts/ProtocolDistributionChart';
// CHANGED: Import Deck.gl version instead of SVG version
import { GeographicThreatMapDeckGL } from './Charts/GeographicThreatMapDeckGL';
import { SystemHealthSensors } from './Charts/SystemHealthSensors';
import { RecentCriticalThreats } from './Tables/RecentCriticalThreats';
import { TopNetworkTalkers } from './Tables/TopNetworkTalkers';
import { SkeletonLoader } from '@/shared/ui/SkeletonLoader';

export function OverviewDashboard() {
  const { data, isLoading, isError } = useOverviewData();

  if (isLoading) return <SkeletonLoader type="dashboard" />;
  if (isError) return <div style={{ padding: '1rem', color: 'var(--accent-danger)', fontFamily: 'var(--font-mono)', fontSize: '0.85rem' }}>Error loading overview data</div>;
  if (!data) return <div style={{ padding: '1rem', color: 'var(--text-muted)', fontFamily: 'var(--font-mono)', fontSize: '0.85rem' }}>No data available</div>;

  // Normalize: kalau backend kirim null/undefined untuk array field, fallback ke []
  const timeline = data.timeline ?? [];
  const threatCategories = data.threatCategories ?? [];
  const topCountries = data.topCountries ?? [];
  const protocolDistribution = data.protocolDistribution ?? [];
  const recentCriticalThreats = data.recentCriticalThreats ?? [];
  const topTalkers = data.topTalkers ?? [];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '1.25rem' }}>

      {/* 1. Stats Grid (8 cards) */}
      <StatsGrid stats={data.stats} />

      {/* 2. Threat Timeline + Threat Categories (side-by-side) */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1.25rem' }}>
        <ThreatTimelineChart data={timeline} />
        <ThreatCategoriesChart data={threatCategories} />
      </div>

      {/* 3. Top Threat Countries + Protocol Distribution (side-by-side) */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1.25rem' }}>
        <TopCountriesChart data={topCountries} />
        <ProtocolDistributionChart data={protocolDistribution} />
      </div>

      {/* 4. Geographic Threat Distribution (full width) - NOW WITH DECK.GL! */}
      <GeographicThreatMapDeckGL data={topCountries} totalThreats={data.stats.totalThreats} />

      {/* 5. Recent Critical Threats Table (full width) */}
      <RecentCriticalThreats data={recentCriticalThreats} />

      {/* 6. Top Network Talkers (full width) */}
      <TopNetworkTalkers data={topTalkers} />

      {/* 7. System Health & Sensors (full width) */}
      <SystemHealthSensors />
    </div>
  );
}