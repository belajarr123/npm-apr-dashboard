import React, { useState } from 'react';
import { BandwidthAnalysisDashboard } from './BandwidthAnalysisDashboard';
import { TimeRange } from '../bandwidth-analysis-types';
import '../styles/bandwidth-analysis.css';

export const BandwidthAnalysisPage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('1h');

  return (
    <div className="bandwidth-analysis-page">
      <BandwidthAnalysisDashboard
        timeRange={timeRange}
        onTimeRangeChange={setTimeRange}
      />
    </div>
  );
};
