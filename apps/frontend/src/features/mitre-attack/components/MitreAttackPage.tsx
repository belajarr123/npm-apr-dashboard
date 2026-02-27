// features/mitre-attack/components/MitreAttackPage.tsx
// Wrapper page — manages timeRange state and renders MitreAttackDashboard
import { useState } from 'react';
import { MitreAttackDashboard } from './MitreAttackDashboard';

export default function MitreAttackPage() {
  const [timeRange, setTimeRange] = useState('7d');

  return (
    <MitreAttackDashboard
      timeRange={timeRange}
      onTimeRangeChange={setTimeRange}
    />
  );
}