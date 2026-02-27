import React, { useState } from 'react';
import { ProtocolDistributionDashboard } from './ProtocolDistributionDashboard';
import { TimeRange } from '../protocol-distribution-types';
import '../styles/protocol-distribution.css';

export const ProtocolDistributionPage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('24h');

  return (
    <div className="protocol-distribution-page">
      <ProtocolDistributionDashboard 
        timeRange={timeRange}
        onTimeRangeChange={setTimeRange}
      />
    </div>
  );
};
