import { useQuery } from '@tanstack/react-query';
import { eventAnalysisApi } from '../api/eventAnalysisApi';
import type { EventFilters } from '../types';

export const useEventAnalysis = (filters?: EventFilters) => {
  return useQuery({
    queryKey: ['eventAnalysis', filters],
    queryFn: () => eventAnalysisApi.getEventAnalysis(filters),
    refetchInterval: 30000,
    staleTime: 15000,
    select: (api: any) => {
      // Unwrap response envelope jika ada (sama seperti pattern useOverviewData)
      const d = api?.data ?? api;
      if (!d) return buildEmpty();

      // ── Helper: safe number read dengan fallback 0 ──
      const num = (v: any): number =>
        typeof v === 'number' ? v : 0;

      // ── Normalize EventStats ──
      // Go model pakai explicit camelCase json tags (totalEvents, dll)
      const rawStats = d.stats ?? {};
      const stats = {
        totalEvents:           num(rawStats.totalEvents),
        totalEventsChange:     num(rawStats.totalEventsChange),
        highSeverityEvents:    num(rawStats.highSeverityEvents),
        highSeverityChange:    num(rawStats.highSeverityChange),
        eventsAnalyzedPercent: num(rawStats.eventsAnalyzedPercent),
        eventsAnalyzed:        num(rawStats.eventsAnalyzed),
        anomaliesDetected:     num(rawStats.anomaliesDetected),
        anomaliesChange:       num(rawStats.anomaliesChange),
        lastUpdate:            rawStats.lastUpdate ?? new Date().toISOString(),
      };

      // ── Normalize EventVolumeDataPoint[] ──
      const eventVolume = (d.eventVolume ?? []).map((p: any) => ({
        timestamp: p.timestamp ?? '',
        count:     num(p.count),
      }));

      // ── Normalize EventSourceData[] ──
      const eventSources = (d.eventSources ?? []).map((s: any) => ({
        source:     s.source ?? '',
        count:      num(s.count),
        percentage: num(s.percentage),
      }));

      // ── Normalize EventTypeData[] ──
      const eventTypes = (d.eventTypes ?? []).map((t: any) => ({
        eventType:  t.eventType ?? '',
        count:      num(t.count),
        percentage: num(t.percentage),
      }));

      // ── Normalize ZeekEventData[] ──
      const zeekEvents = (d.zeekEvents ?? []).map((z: any) => ({
        eventType: z.eventType ?? '',
        count:     num(z.count),
      }));

      // ── Normalize SuricataEventData[] ──
      const suricataEvents = (d.suricataEvents ?? []).map((s: any) => ({
        category: s.category ?? '',
        count:    num(s.count),
      }));

      // ── Normalize SecurityEvent[] (recentEvents) ──
      const recentEvents = (d.recentEvents ?? []).map((e: any) => ({
        timestamp: e.timestamp ?? '',
        source:    e.source    ?? '',
        eventType: e.eventType ?? '',
        severity:  e.severity  ?? '',
        sourceIp:  e.sourceIp  ?? e.source_ip ?? '',
        destIp:    e.destIp    ?? e.dest_ip   ?? '',
        protocol:  e.protocol  ?? '',
        details:   e.details   ?? '',
      }));

      // ── Normalize TopEventGenerator[] ──
      const topGenerators = (d.topGenerators ?? []).map((g: any) => ({
        rank:        num(g.rank),
        ipAddress:   g.ipAddress   ?? g.ip_address ?? '',
        hostname:    g.hostname    ?? '',
        totalEvents: num(g.totalEvents ?? g.total_events),
        status:      g.status      ?? 'normal',
        severityBreakdown: {
          critical: num(g.severityBreakdown?.critical ?? g.severity_breakdown?.critical),
          high:     num(g.severityBreakdown?.high     ?? g.severity_breakdown?.high),
          medium:   num(g.severityBreakdown?.medium   ?? g.severity_breakdown?.medium),
          low:      num(g.severityBreakdown?.low      ?? g.severity_breakdown?.low),
        },
      }));

      // ── Normalize TopEventType[] ──
      const topEventTypes = (d.topEventTypes ?? []).map((t: any) => ({
        eventType:   t.eventType   ?? t.event_type ?? '',
        count:       num(t.count),
        percentage:  num(t.percentage),
        avgSeverity: t.avgSeverity ?? t.avg_severity ?? 'low',
      }));

      // ── Normalize EventDeepDive ──
      const raw = d.deepDive ?? {};
      const deepDive = {
        peakHour:                     raw.peakHour                      ?? raw.peak_hour                       ?? '--:-- - --:--',
        peakHourEvents:               num(raw.peakHourEvents            ?? raw.peak_hour_events),
        topSourceCountry:             raw.topSourceCountry              ?? raw.top_source_country              ?? 'Unknown',
        topSourceCountryPercentage:   num(raw.topSourceCountryPercentage ?? raw.top_source_country_percentage),
        secondSourceCountry:          raw.secondSourceCountry           ?? raw.second_source_country           ?? 'Unknown',
        secondSourceCountryPercentage: num(raw.secondSourceCountryPercentage ?? raw.second_source_country_percentage),
        mostTargetedAsset:            raw.mostTargetedAsset             ?? raw.most_targeted_asset             ?? 'Unknown',
        mostTargetedAssetEvents:      num(raw.mostTargetedAssetEvents   ?? raw.most_targeted_asset_events),
        avgResponseTime:              num(raw.avgResponseTime           ?? raw.avg_response_time),
      };

      return {
        stats,
        eventVolume,
        eventSources,
        eventTypes,
        zeekEvents,
        suricataEvents,
        recentEvents,
        topGenerators,
        topEventTypes,
        deepDive,
      };
    },
  });
};

// buildEmpty: nilai default saat data belum tersedia / error
function buildEmpty() {
  return {
    stats: {
      totalEvents: 0, totalEventsChange: 0,
      highSeverityEvents: 0, highSeverityChange: 0,
      eventsAnalyzedPercent: 0, eventsAnalyzed: 0,
      anomaliesDetected: 0, anomaliesChange: 0,
      lastUpdate: new Date().toISOString(),
    },
    eventVolume:    [],
    eventSources:   [],
    eventTypes:     [],
    zeekEvents:     [],
    suricataEvents: [],
    recentEvents:   [],
    topGenerators:  [],
    topEventTypes:  [],
    deepDive: {
      peakHour: '--:-- - --:--', peakHourEvents: 0,
      topSourceCountry: 'Unknown', topSourceCountryPercentage: 0,
      secondSourceCountry: 'Unknown', secondSourceCountryPercentage: 0,
      mostTargetedAsset: 'Unknown', mostTargetedAssetEvents: 0,
      avgResponseTime: 0,
    },
  };
}