import React from 'react';
import { CognitiveProfile } from '@/types';

interface ProfileStatsProps {
  profile: CognitiveProfile;
}

export function ProfileStats({ profile }: ProfileStatsProps) {
  const formatConfidence = (confidence: number) => {
    return `${Math.round(confidence * 100)}%`;
  };

  const getConfidenceColor = (confidence: number) => {
    if (confidence >= 0.7) return 'text-green-600 bg-green-100';
    if (confidence >= 0.4) return 'text-yellow-600 bg-yellow-100';
    return 'text-red-600 bg-red-100';
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    });
  };

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
      <h2 className="text-lg font-semibold text-gray-900 mb-4">Profile Statistics</h2>
      
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <div className="bg-gray-50 rounded-lg p-4">
          <div className="text-2xl font-bold text-gray-900">{profile.interaction_count}</div>
          <div className="text-sm text-gray-600">Total Interactions</div>
        </div>
        
        <div className="bg-gray-50 rounded-lg p-4">
          <div className={`inline-flex items-center px-2 py-1 rounded-full text-sm font-medium ${getConfidenceColor(profile.length_confidence)}`}>
            {formatConfidence(profile.length_confidence)}
          </div>
          <div className="text-sm text-gray-600 mt-1">Length Confidence</div>
        </div>
        
        <div className="bg-gray-50 rounded-lg p-4">
          <div className={`inline-flex items-center px-2 py-1 rounded-full text-sm font-medium ${getConfidenceColor(profile.structure_confidence)}`}>
            {formatConfidence(profile.structure_confidence)}
          </div>
          <div className="text-sm text-gray-600 mt-1">Structure Confidence</div>
        </div>
        
        <div className="bg-gray-50 rounded-lg p-4">
          <div className="text-sm font-medium text-gray-900">{formatDate(profile.last_updated)}</div>
          <div className="text-sm text-gray-600">Last Updated</div>
        </div>
      </div>

      <div className="space-y-4">
        <div>
          <div className="flex justify-between items-center mb-2">
            <span className="text-sm font-medium text-gray-700">Length Preference Learning</span>
            <span className="text-sm text-gray-600">{formatConfidence(profile.length_confidence)}</span>
          </div>
          <div className="w-full bg-gray-200 rounded-full h-2">
            <div 
              className="bg-blue-600 h-2 rounded-full transition-all duration-300"
              style={{ width: `${profile.length_confidence * 100}%` }}
            ></div>
          </div>
        </div>
        
        <div>
          <div className="flex justify-between items-center mb-2">
            <span className="text-sm font-medium text-gray-700">Structure Preference Learning</span>
            <span className="text-sm text-gray-600">{formatConfidence(profile.structure_confidence)}</span>
          </div>
          <div className="w-full bg-gray-200 rounded-full h-2">
            <div 
              className="bg-green-600 h-2 rounded-full transition-all duration-300"
              style={{ width: `${profile.structure_confidence * 100}%` }}
            ></div>
          </div>
        </div>
      </div>

      <div className="mt-6 p-4 bg-blue-50 rounded-lg">
        <div className="flex items-start">
          <div className="text-blue-600 mr-3 mt-0.5">💡</div>
          <div>
            <div className="text-sm font-medium text-blue-900">How it works</div>
            <div className="text-sm text-blue-700 mt-1">
              The system learns your preferences by observing your feedback patterns. 
              Higher confidence scores mean more personalized responses.
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}