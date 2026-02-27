import React from 'react';
import { Device, DeviceType } from '../types';

interface DevicesTableProps {
  devices: Device[];
}

export const DevicesTable: React.FC<DevicesTableProps> = ({ devices }) => {
  const getDeviceTypeClass = (type: DeviceType): string => {
    const classes: Record<DeviceType, string> = {
      router: 'device-type router',
      switch: 'device-type switch',
      firewall: 'device-type firewall',
      server: 'device-type server',
      workstation: 'device-type workstation',
      iot: 'device-type iot',
      unknown: 'device-type unknown',
    };
    return classes[type] || 'device-type unknown';
  };

  const getStatusClass = (status: string): string => {
    const statusMap: Record<string, string> = {
      online: 'status-online',
      offline: 'status-offline',
      warning: 'status-warning',
    };
    return statusMap[status.toLowerCase()] || 'status-offline';
  };

  return (
    <div className="table-card">
      <h3>🔍 Network Topology Details</h3>
      <table>
        <thead>
          <tr>
            <th>Device</th>
            <th>Type</th>
            <th>IP Address</th>
            <th>MAC Address</th>
            <th>Connections</th>
            <th>Uptime</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {devices.map((device) => (
            <tr key={device.id}>
              <td><strong>{device.name}</strong></td>
              <td>
                <span className={getDeviceTypeClass(device.type)}>
                  {device.type.charAt(0).toUpperCase() + device.type.slice(1)}
                </span>
              </td>
              <td><code>{device.ipAddress}</code></td>
              <td><code>{device.macAddress}</code></td>
              <td>{device.connections}</td>
              <td>{device.uptime}</td>
              <td>
                <span className={getStatusClass(device.status)}>
                  {device.status.charAt(0).toUpperCase() + device.status.slice(1)}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
