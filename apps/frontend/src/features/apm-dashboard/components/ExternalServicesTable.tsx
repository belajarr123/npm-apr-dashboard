import React from 'react';
import { ExternalService } from '../apm-types';

interface ExternalServicesTableProps {
  services: ExternalService[];
}

export const ExternalServicesTable: React.FC<ExternalServicesTableProps> = ({ services }) => {
  const getStatusClass = (status: string): string => {
    switch (status.toLowerCase()) {
      case 'healthy':
        return 'status-online';
      case 'warning':
        return 'status-investigating';
      case 'critical':
        return 'status-critical';
      default:
        return 'status-online';
    }
  };

  return (
    <div className="table-card">
      <h3>🌐 External Services</h3>
      <table>
        <thead>
          <tr>
            <th>Service</th>
            <th>Requests/min</th>
            <th>Avg Latency</th>
            <th>Success Rate</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {services.map((service, index) => (
            <tr key={index}>
              <td><strong>{service.service}</strong></td>
              <td>{service.requests_per_min}</td>
              <td>{service.avg_latency}ms</td>
              <td>{service.success_rate.toFixed(1)}%</td>
              <td>
                <span className={getStatusClass(service.status)}>
                  {service.status.charAt(0).toUpperCase() + service.status.slice(1)}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
