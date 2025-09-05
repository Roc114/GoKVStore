"use client";

import { useState } from 'react';
import { rpcClient } from '../lib/rpc-client';

export default function GetOperation() {
  const [key, setKey] = useState('');
  const [result, setResult] = useState<{ found: boolean; value: string; message: string } | null>(null);
  const [isLoading, setIsLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!key.trim()) {
      setResult({ found: false, value: '', message: 'Key cannot be empty' });
      return;
    }

    setIsLoading(true);
    setResult(null);

    try {
      const response = await rpcClient.get(key);
      setResult(response);
    } catch (error) {
      setResult({
        found: false,
        value: '',
        message: `Error: ${error instanceof Error ? error.message : 'Unknown error'}`
      });
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="bg-white p-6 rounded-lg shadow-md">
      <h2 className="text-xl font-semibold mb-4 text-gray-800">Get Operation</h2>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label htmlFor="getKey" className="block text-sm font-medium text-gray-700 mb-2">
            Key
          </label>
          <input
            type="text"
            id="getKey"
            value={key}
            onChange={(e) => setKey(e.target.value)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            placeholder="Enter key to retrieve"
            disabled={isLoading}
          />
        </div>
        <button
          type="submit"
          disabled={isLoading || !key.trim()}
          className="w-full bg-green-600 text-white py-2 px-4 rounded-md hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-green-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          {isLoading ? 'Getting...' : 'Get'}
        </button>
      </form>
      
      {result && (
        <div className={`mt-4 p-4 rounded-md ${
          result.found 
            ? 'bg-green-50 border border-green-200' 
            : 'bg-yellow-50 border border-yellow-200'
        }`}>
          <div className="flex items-start space-x-3">
            <div className={`flex-shrink-0 w-5 h-5 rounded-full ${
              result.found ? 'bg-green-400' : 'bg-yellow-400'
            }`}></div>
            <div className="flex-1">
              <p className={`text-sm font-medium ${
                result.found ? 'text-green-800' : 'text-yellow-800'
              }`}>
                {result.message}
              </p>
              {result.found && result.value && (
                <div className="mt-2">
                  <p className="text-xs text-gray-600 mb-1">Value:</p>
                  <div className="bg-gray-100 p-2 rounded text-sm font-mono break-all">
                    {result.value}
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
