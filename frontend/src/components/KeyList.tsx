'use client';

import { useState, useEffect } from 'react';
import { rpcClient } from '../lib/rpc-client';

interface KeyListProps {
  refreshTrigger?: number; // 用于触发刷新的计数器
}

export default function KeyList({ refreshTrigger }: KeyListProps) {
  const [keys, setKeys] = useState<string[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);

  const fetchKeys = async () => {
    setIsLoading(true);
    setError(null);
    try {
      const result = await rpcClient.getKeys();
      setKeys(result.keys);
      setLastUpdated(new Date());
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch keys');
      console.error('Failed to fetch keys:', err);
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    fetchKeys();
  }, [refreshTrigger]);

  const handleRefresh = () => {
    fetchKeys();
  };

  return (
    <div className="bg-white p-6 rounded-lg shadow-md">
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-xl font-semibold text-gray-800">Key List</h2>
        <button
          onClick={handleRefresh}
          disabled={isLoading}
          className="px-3 py-1 text-sm bg-blue-600 text-white rounded hover:bg-blue-700 disabled:opacity-50 transition-colors"
        >
          {isLoading ? 'Refreshing...' : 'Refresh'}
        </button>
      </div>

      {lastUpdated && (
        <p className="text-sm text-gray-500 mb-4">
          Last updated: {lastUpdated.toLocaleTimeString()}
        </p>
      )}

      {error && (
        <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded-md">
          <p className="text-red-600 text-sm">Error: {error}</p>
        </div>
      )}

      {isLoading && !error && (
        <div className="text-center py-8">
          <div className="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
          <p className="text-gray-500 mt-2">Loading keys...</p>
        </div>
      )}

      {!isLoading && !error && (
        <div>
          <div className="mb-4">
            <span className="text-sm text-gray-600">
              Total keys: <span className="font-medium text-gray-900">{keys.length}</span>
            </span>
          </div>

          {keys.length === 0 ? (
            <div className="text-center text-gray-500 py-8">
              <p>No keys found</p>
              <p className="text-sm mt-1">Add some key-value pairs to see them here</p>
            </div>
          ) : (
            <div className="space-y-2">
              {keys.map((key, index) => (
                <div
                  key={index}
                  className="flex items-center justify-between p-3 bg-gray-50 rounded-md border"
                >
                  <div className="flex items-center space-x-3">
                    <div className="w-2 h-2 bg-blue-500 rounded-full"></div>
                    <span className="font-mono text-sm text-gray-800">{key}</span>
                  </div>
                  <div className="text-xs text-gray-500">
                    Key #{index + 1}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
