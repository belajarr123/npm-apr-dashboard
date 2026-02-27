import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { TimeRangeProvider } from './contexts/TimeRangeContext';
import { ThemeProvider } from './contexts/ThemeContext';
import Layout from './layouts/Layout';
import OverviewPage from './features/overview/components//OverviewPage';
import ActiveThreatsPage from './features/active-threats/components/ActiveThreatsPage';
import ThreatTimelinePage from './features/threat-timeline/components/ThreatTimelinePage';
import { ThreatIntelligencePage } from './features/threat-intelligence/components/ThreatIntelligencePage';
import MitreAttackPage from './features/mitre-attack/components/MitreAttackPage';
import EventAnalysisPage from './features/event-analysis/components/EventAnalysisPage';
import EventCorrelationPage from './features/event-correlation/components/EventCorrelationPage';
import RecordsPage from './features/records/components/RecordsPage';
import { ActiveIncidentsPage } from './features/active-incidents/components/ActiveIncidentsPage';
import { IncidentResponsePage } from './features/incident-response/components/IncidentResponsePage';
import { APMPage } from './features/apm-dashboard/components/APMPage';
import { PacketLossPage } from './features/packet-loss/components/PacketLossPage';
import { BandwidthAnalysisPage } from './features/bandwidth-analysis/components/BandwidthAnalysisPage';
import { LatencyPage } from './features/latency/components/LatencyPage';
import { FlowAnalysisPage } from './features/flow-analysis/components/FlowAnalysisPage';
import { TopTalkerPage } from './features/top-talker/components/TopTalkerPage';
import { ProtocolDistributionPage } from './features/protocol-distribution/components/ProtocolDistributionPage';
import { ResponseTimePage } from './features/response-time/components/ResponseTimePage';
import { TransactionTracingPage } from './features/transaction-tracing/components/TransactionTracingPage';
import { ErrorRatePage } from './features/error-rate/components/ErrorRatePage';
import { DatabasePerformancePage } from './features/database-performance/components/DatabasePerformancePage';
import { CPUUsagePage } from './features/cpu-usage/components/CPUUsagePage';
import {MemoryUsagePage } from './features/memory-usage/components/MemoryUsagePage';
import {NetworkOverviewPage } from './features/network-overview/components/NetworkOverviewPage';
import {NetworkMappingPage } from './features/network-mapping/components/NetworkMappingPage';
import {AssetInventoryPage } from './features/asset-inventory/components/AssetInventoryPage';
import {GeolocationPage } from './features/geolocation/components/GeolocationPage';
import {IPReputationPage } from './features/ip-reputation/components/IPReputationPage';
import {ASNTrackingPage } from './features/asn-tracking/components/ASNTrackingPage';
import {DPIPage } from './features/dpi/components/DPIPage';
import {SessionAnalysisPage } from './features/session-analysis/components/SessionAnalysisPage';
import {AnomalyPage } from './features/anomaly/components/AnomalyPage';

// Detail pages — folder names use underscore convention (default exports)
import BlockedIPsDetailPage from './features/blocked_ips_detail/components/BlockedIPsDetailPage';
import CriticalIncidentsDetailPage from './features/critical_incidents_detail/components/CriticalIncidentsDetailPage';
import EventsDetailPage from './features/events_detail/components/EventsDetailPage';
import MitreAttackPageDetail from './features/mitre_attack_detail/components/MitreAttackPage';
import ResponseTimePageDetail from './features/response_time_detail/components/ResponseTimePage';
import ThreatsDetailPage from './features/threats_detail/components/ThreatsDetailPage';
import ThroughputDetailPage from './features/throughput_detail/components/ThroughputDetailPage';
import UniqueIPsDetailPage from './features/unique_ips_detail/components/UniqueIPsDetailPage';
import EventsHourDetailPage from './features/events_hour_detail/components/EventsHourDetailPage';
import EventCorrelationDetailPage from './features/event_correlation_detail/components/EventCorrelationDetailPage';

import './App.css';
import './theme.css';
import './theme-override.css';
import './sidebar-theme.css';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: 1,
    },
  },
});

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <ThemeProvider>
        <TimeRangeProvider>
          <Router>
            <Layout>
              <Routes>
                <Route path="/" element={<OverviewPage />} />
                <Route path="/overview" element={<OverviewPage />} />
                <Route path="/threats/active" element={<ActiveThreatsPage />} />
                <Route path="/threats/timeline" element={<ThreatTimelinePage />} />
                <Route path="/threats/intelligence" element={<ThreatIntelligencePage />} />
                <Route path="/threats/mitre" element={<MitreAttackPage />} />
                <Route path="/events/analysis" element={<EventAnalysisPage />} />
                <Route path="/events/correlation" element={<EventCorrelationPage />} />
                <Route path="/detection/records" element={<RecordsPage />} />
                <Route path="/incidents/active" element={<ActiveIncidentsPage />} />
                <Route path="/incidents/response" element={<IncidentResponsePage />} />
                <Route path="/apm-dashboard" element={<APMPage />} />
                <Route path="/performance/packet-loss" element={<PacketLossPage />} />
                <Route path="/performance/bandwidth" element={<BandwidthAnalysisPage />} />
                <Route path="/performance/latency" element={<LatencyPage />} />
                <Route path="/traffic/flow" element={<FlowAnalysisPage />} />
                <Route path="/traffic/top-talkers" element={<TopTalkerPage />} />
                <Route path="/traffic/protocols" element={<ProtocolDistributionPage />} />
                <Route path="/app-perf/response-time" element={<ResponseTimePage />} />
                <Route path="/app-perf/tracing" element={<TransactionTracingPage />} />
                <Route path="/app-perf/errors" element={<ErrorRatePage />} />
                <Route path="/db-performance" element={<DatabasePerformancePage />} />
                <Route path="/resources/cpu" element={<CPUUsagePage />} />
                <Route path="/resources/memory" element={<MemoryUsagePage />} />
                <Route path="/network/overview" element={<NetworkOverviewPage />} />
                <Route path="/network/mapping" element={<NetworkMappingPage />} />
                <Route path="/network/inventory" element={<AssetInventoryPage />} />
                <Route path="/network/geo" element={<GeolocationPage />} />
                <Route path="/network/reputation" element={<IPReputationPage />} />
                <Route path="/network/domains" element={<ASNTrackingPage />} />
                <Route path="/protocol/http" element={<DPIPage />} />
                <Route path="/protocol/dns" element={<SessionAnalysisPage />} />
                <Route path="/protocol/tls" element={<AnomalyPage />} />

                <Route path="/network/blocked-ips" element={<BlockedIPsDetailPage />} />
                <Route path="/incidents/detail" element={<CriticalIncidentsDetailPage />} />
                <Route path="/events/detail" element={<EventsDetailPage />} />
                <Route path="/threats/mitre-attack" element={<MitreAttackPageDetail />} />
                <Route path="/performance/response-time" element={<ResponseTimePageDetail />} />
                <Route path="/threats/detail" element={<ThreatsDetailPage />} />
                <Route path="/network/throughput" element={<ThroughputDetailPage />} />
                <Route path="/network/unique-ips" element={<UniqueIPsDetailPage />} />
                <Route path="/monitoring/events-hour" element={<EventsHourDetailPage />} />
                <Route path="/security/event-correlation/:id" element={<EventCorrelationDetailPage />} />

              </Routes>
            </Layout>
          </Router>
        </TimeRangeProvider>
      </ThemeProvider>
    </QueryClientProvider>
  );
}

export default App;