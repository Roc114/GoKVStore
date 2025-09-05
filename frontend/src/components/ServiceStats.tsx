'use client';

import { useState, useEffect } from 'react';
import { rpcClient } from '../lib/rpc-client';

interface ServiceStats {
  service_stats: {
    total_requests: number;
    last_request_at: string;
    uptime: number;
  };
  connection_pool: {
    max_connections: number;
    active_connections: number;
    total_connections: number;
    rejected_connections: number;
  };
  store_stats: {
    total_keys: number;
    read_count: number;
    write_count: number;
  };
}

export default function ServiceStats() {
  const [stats, setStats] = useState<ServiceStats | null>(null);
  const [health, setHealth] = useState<string>('unknown');
  const [isLoading, setIsLoading] = useState(false);
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);

  const fetchStats = async () => {
    setIsLoading(true);
    try {
      const [statsData, healthData] = await Promise.all([
        rpcClient.getStats(),
        rpcClient.healthCheck()
      ]);
      
      setStats(statsData);
      setHealth(healthData.status);
      setLastUpdated(new Date());
    } catch (error) {
      console.error('Failed to fetch stats:', error);
      setHealth('error');
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    fetchStats();
    const interval = setInterval(fetchStats, 5000); // 每5秒更新一次
    return () => clearInterval(interval);
  }, []);

  const getHealthColor = (status: string) => {
    switch (status) {
      case 'healthy': return 'bg-green-500';
      case 'error': return 'bg-red-500';
      default: return 'bg-yellow-500';
    }
  };

  const getHealthText = (status: string) => {
    switch (status) {
      case 'healthy': return 'Healthy';
      case 'error': return 'Error';
      default: return 'Unknown';
    }
  };

  return (
    <div className="bg-white p-6 rounded-lg shadow-md">
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-xl font-semibold text-gray-800">Service Status</h2>
        <button
          onClick={fetchStats}
          disabled={isLoading}
          className="px-3 py-1 text-sm bg-blue-600 text-white rounded hover:bg-blue-700 disabled:opacity-50 transition-colors"
        >
          {isLoading ? 'Refreshing...' : 'Refresh'}
        </button>
      </div>

      {/* Health Status */}
      <div className="mb-6 p-4 bg-gray-50 rounded-lg">
        <div className="flex items-center space-x-3">
          <div className={`w-3 h-3 rounded-full ${getHealthColor(health)}`}></div>
          <span className="font-medium text-gray-700">
            Status: {getHealthText(health)}
          </span>
        </div>
        {lastUpdated && (
          <p className="text-sm text-gray-500 mt-2">
            Last updated: {lastUpdated.toLocaleTimeString()}
          </p>
        )}
      </div>

      {stats && (
        <div className="space-y-4">
          {/* Service Stats */}
          <div className="border border-gray-200 rounded-lg p-4">
            <h3 className="font-medium text-gray-700 mb-3">Service Statistics</h3>
            <div className="grid grid-cols-2 gap-4 text-sm">
              <div>
                <span className="text-gray-500">Total Requests:</span>
                <span className="ml-2 font-medium">{stats.service_stats.total_requests}</span>
              </div>
              <div>
                <span className="text-gray-500">Uptime:</span>
                <span className="ml-2 font-medium">{stats.service_stats.uptime}</span>
              </div>
              <div>
                <span className="text-gray-500">Last Request:</span>
                <span className="ml-2 font-medium">
                  {new Date(stats.service_stats.last_request_at).toLocaleString()}
                </span>
              </div>
            </div>
          </div>

          {/* Connection Pool Stats */}
          <div className="border border-gray-200 rounded-lg p-4">
            <h3 className="font-medium text-gray-700 mb-3">Connection Pool</h3>
            <div className="grid grid-cols-2 gap-4 text-sm">
              <div>
                <span className="text-gray-500">Active:</span>
                <span className="ml-2 font-medium">
                  {stats.connection_pool.active_connections} / {stats.connection_pool.max_connections}
                </span>
              </div>
              <div>
                <span className="text-gray-500">Total:</span>
                <span className="ml-2 font-medium">{stats.connection_pool.total_connections}</span>
              </div>
              <div>
                <span className="text-gray-500">Rejected:</span>
                <span className="ml-2 font-medium">{stats.connection_pool.rejected_connections}</span>
              </div>
            </div>
          </div>

          {/* Store Stats */}
          <div className="border border-gray-200 rounded-lg p-4">
            <h3 className="font-medium text-gray-700 mb-3">Storage Statistics</h3>
            <div className="grid grid-cols-2 gap-4 text-sm">
              <div>
                <span className="text-gray-500">Total Keys:</span>
                <span className="ml-2 font-medium">{stats.store_stats.total_keys}</span>
              </div>
              <div>
                <span className="text-gray-500">Read Count:</span>
                <span className="ml-2 font-medium">{stats.store_stats.read_count}</span>
              </div>
              <div>
                <span className="text-gray-500">Write Count:</span>
                <span className="ml-2 font-medium">{stats.store_stats.write_count}</span>
              </div>
            </div>
          </div>
        </div>
      )}

      {!stats && !isLoading && (
        <div className="text-center text-gray-500 py-8">
          No statistics available
        </div>
      )}
    </div>
  );
}
