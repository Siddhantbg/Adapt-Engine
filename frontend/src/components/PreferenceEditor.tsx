'use client';

import React, { useState } from 'react';
import { CognitiveProfile } from '@/types';

interface PreferenceEditorProps {
  profile: CognitiveProfile;
  onUpdate: (updates: Partial<CognitiveProfile>) => Promise<boolean>;
  isUpdating: boolean;
}

export function PreferenceEditor({ profile, onUpdate, isUpdating }: PreferenceEditorProps) {
  const [lengthPreference, setLengthPreference] = useState(profile.length_preference);
  const [structurePreference, setStructurePreference] = useState(profile.structure_preference);
  const [hasChanges, setHasChanges] = useState(false);
  const [updateSuccess, setUpdateSuccess] = useState(false);

  const handleLengthChange = (value: 'short' | 'medium' | 'long') => {
    setLengthPreference(value);
    setHasChanges(value !== profile.length_preference || structurePreference !== profile.structure_preference);
    setUpdateSuccess(false);
  };

  const handleStructureChange = (value: 'bullets' | 'prose' | 'mixed') => {
    setStructurePreference(value);
    setHasChanges(lengthPreference !== profile.length_preference || value !== profile.structure_preference);
    setUpdateSuccess(false);
  };

  const handleSave = async () => {
    const success = await onUpdate({
      length_preference: lengthPreference,
      structure_preference: structurePreference,
    });

    if (success) {
      setHasChanges(false);
      setUpdateSuccess(true);
      setTimeout(() => setUpdateSuccess(false), 3000);
    }
  };

  const handleReset = () => {
    setLengthPreference(profile.length_preference);
    setStructurePreference(profile.structure_preference);
    setHasChanges(false);
    setUpdateSuccess(false);
  };

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
      <div className="flex justify-between items-center mb-6">
        <h2 className="text-lg font-semibold text-gray-900">Manual Preference Adjustment</h2>
        {updateSuccess && (
          <div className="flex items-center text-green-600 text-sm">
            <span className="mr-1">✓</span>
            Preferences updated successfully
          </div>
        )}
      </div>

      <div className="space-y-6">
        {/* Length Preference */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-3">
            Response Length Preference
          </label>
          <div className="grid grid-cols-3 gap-3">
            {(['short', 'medium', 'long'] as const).map((option) => (
              <button
                key={option}
                onClick={() => handleLengthChange(option)}
                className={`p-4 border rounded-lg text-center transition-colors ${
                  lengthPreference === option
                    ? 'border-blue-500 bg-blue-50 text-blue-700'
                    : 'border-gray-200 hover:border-gray-300 text-gray-700'
                }`}
              >
                <div className="font-medium capitalize">{option}</div>
                <div className="text-xs text-gray-500 mt-1">
                  {option === 'short' && 'Concise, under 100 words'}
                  {option === 'medium' && 'Balanced, 100-300 words'}
                  {option === 'long' && 'Comprehensive, detailed'}
                </div>
              </button>
            ))}
          </div>
          <div className="mt-2 text-xs text-gray-600">
            Current confidence: {Math.round(profile.length_confidence * 100)}%
          </div>
        </div>

        {/* Structure Preference */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-3">
            Response Structure Preference
          </label>
          <div className="grid grid-cols-3 gap-3">
            {(['bullets', 'prose', 'mixed'] as const).map((option) => (
              <button
                key={option}
                onClick={() => handleStructureChange(option)}
                className={`p-4 border rounded-lg text-center transition-colors ${
                  structurePreference === option
                    ? 'border-green-500 bg-green-50 text-green-700'
                    : 'border-gray-200 hover:border-gray-300 text-gray-700'
                }`}
              >
                <div className="font-medium capitalize">{option}</div>
                <div className="text-xs text-gray-500 mt-1">
                  {option === 'bullets' && 'Bullet points and lists'}
                  {option === 'prose' && 'Paragraph format'}
                  {option === 'mixed' && 'Natural format choice'}
                </div>
              </button>
            ))}
          </div>
          <div className="mt-2 text-xs text-gray-600">
            Current confidence: {Math.round(profile.structure_confidence * 100)}%
          </div>
        </div>

        {/* Action Buttons */}
        <div className="flex justify-between items-center pt-4 border-t border-gray-200">
          <div className="text-sm text-gray-600">
            {hasChanges ? 'You have unsaved changes' : 'No changes to save'}
          </div>
          <div className="flex space-x-3">
            <button
              onClick={handleReset}
              disabled={!hasChanges || isUpdating}
              className="px-4 py-2 text-sm text-gray-600 hover:text-gray-800 disabled:opacity-50"
            >
              Reset
            </button>
            <button
              onClick={handleSave}
              disabled={!hasChanges || isUpdating}
              className="px-4 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {isUpdating ? 'Saving...' : 'Save Changes'}
            </button>
          </div>
        </div>
      </div>

      <div className="mt-6 p-4 bg-yellow-50 rounded-lg">
        <div className="flex items-start">
          <div className="text-yellow-600 mr-3 mt-0.5">⚠️</div>
          <div>
            <div className="text-sm font-medium text-yellow-900">Manual Override</div>
            <div className="text-sm text-yellow-700 mt-1">
              Manual adjustments will override learned preferences. The system will continue 
              learning from your future interactions.
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}