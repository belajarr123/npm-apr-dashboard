import { OverviewDashboard } from './OverviewDashboard';

export default function OverviewPage() {
  return (
    <div className="page-container">
      <div className="page-header">
        <div className="page-breadcrumb">
          <span className="breadcrumb-item">Security</span>
          <span className="breadcrumb-separator">/</span>
          <span className="breadcrumb-item active">Overview</span>
        </div>
        <h1 className="page-title">Security Overview Dashboard</h1>
        <p className="page-subtitle">Network Detection &amp; Response + Application Performance Monitoring</p>
      </div>
      <OverviewDashboard />
    </div>
  );
}
