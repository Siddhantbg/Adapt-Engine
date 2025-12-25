'use client';

import React, { useState, useEffect } from 'react';
import { Layout } from "@/components/Layout";
import { ProtectedRoute } from "@/components/ProtectedRoute";
import { Metrics } from "@/types";
import { apiClient } from "@/lib/api";

export default function MetricsPage() {
  const [metrics, setMetrics] = useState<Metrics | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchMetrics = async () => {
      try {
        const response = await apiClient.getMetrics();
        
        if (response.error) {
          setError(response.error.message);
          return;
        }

        if (response.data) {
          setMetrics(response.data as Metrics);
        }
      } catch (err) {
        console.error('Metrics fetch error:', err);
        setError('Failed to load metrics data');
      } finally {
        setIsLoading(false);
      }
    };

    fetchMetrics();
  }, []);

  if (isLoading) {
    return (
      <ProtectedRoute>
        <Layout>
          <div className="p-6">
            <div className="max-w-4xl mx-auto">
              <div className="flex items-center justify-center py-12">
                <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
                <span className="ml-3 text-gray-600">Loading metrics...</span>
              </div>
            </div>
          </div>
        </Layout>
      </ProtectedRoute>
    );
  }

  return (
    <ProtectedRoute>
      <Layout>
        <div className="p-6">
          <div className="max-w-4xl mx-auto">
            <h1 className="text-2xl font-bold text-gray-900 mb-6">System Metrics</h1>
            
            {error ? (
              <div className="bg-red-50 border border-red-200 rounded-lg p-6 text-center">
                <div className="text-red-600 mb-2">⚠️ Error Loading Metrics</div>
                <div className="text-red-700">{error}</div>
              </div>
            ) : metrics ? (
              <div className="space-y-6">
                {/* Overview Stats */}
                <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                  <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
                    <div className="text-2xl font-bold text-gray-900">{metrics.total_users}</div>
                    <div className="text-sm text-gray-600">Total Users</div>
                  </div>
                  
                  <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
                    <div className="text-2xl font-bold text-gray-900">
                      {(metrics.avg_reprompt_rate * 100).toFixed(1)}%
                    </div>
                    <div className="text-sm text-gray-600">Average Re-prompt Rate</div>
                  </div>
                  
                  <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
                    <div className={`text-2xl font-bold ${
                      metrics.reprompt_rate_trend < 0 ? 'text-green-600' : 'text-red-600'
                    }`}>
                      {metrics.reprompt_rate_trend > 0 ? '+' : ''}{(metrics.reprompt_rate_trend * 100).toFixed(1)}%
                    </div>
                    <div className="text-sm text-gray-600">Trend (Lower is Better)</div>
                  </div>
                </div>

                {/* Feedback Categories */}
                <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
                  <h2 className="text-lg font-semibold text-gray-900 mb-4">Feedback Categories</h2>
                  <div className="space-y-4">
                    {Object.entries(metrics.feedback_categories).map(([category, percentage]) => (
                      <div key={category}>
                        <div className="flex justify-between items-center mb-2">
                          <span className="text-sm font-medium text-gray-700 capitalize">{category}</span>
                          <span className="text-sm text-gray-600">{(percentage * 100).toFixed(1)}%</span>
                        </div>
                        <div className="w-full bg-gray-200 rounded-full h-2">
                          <div 
                            className={`h-2 rounded-full transition-all duration-300 ${
                              category === 'length' ? 'bg-blue-600' :
                              category === 'structure' ? 'bg-green-600' : 'bg-yellow-600'
                            }`}
                            style={{ width: `${percentage * 100}%` }}
                          ></div>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>

                {/* Insights */}
                <div className="bg-blue-50 rounded-lg p-6">
                  <h2 className="text-lg font-semibold text-blue-900 mb-4">Insights</h2>
                  <div className="space-y-2 text-sm text-blue-700">
                    {metrics.reprompt_rate_trend < 0 && (
                      <div>✅ Re-prompt rate is decreasing - personalization is working!</div>
                    )}
                    {metrics.avg_reprompt_rate < 0.2 && (
                      <div>🎯 Low re-prompt rate indicates effective personalization</div>
                    )}
                    {metrics.feedback_categories.length > 0.5 && (
                      <div>📏 Length feedback is the most common - focus on length adaptation</div>
                    )}
                    {metrics.feedback_categories.structure > 0.3 && (
                      <div>📋 Structure feedback is significant - improve format adaptation</div>
                    )}
                  </div>
                </div>
              </div>
            ) : (
              <div className="bg-gray-50 border border-gray-200 rounded-lg p-6 text-center">
                <div className="text-gray-600">No metrics data available</div>
              </div>
            )}
          </div>
        </div>
      </Layout>
    </ProtectedRoute>
  );
}