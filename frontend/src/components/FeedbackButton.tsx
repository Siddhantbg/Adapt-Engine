'use client';

import React, { useState } from 'react';
import { apiClient } from '@/lib/api';

interface FeedbackButtonProps {
  interactionId: string;
  onFeedbackSent?: () => void;
}

export function FeedbackButton({ interactionId, onFeedbackSent }: FeedbackButtonProps) {
  const [showFeedback, setShowFeedback] = useState(false);
  const [feedback, setFeedback] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [submitted, setSubmitted] = useState(false);

  const handleSubmitFeedback = async () => {
    if (!feedback.trim()) return;

    setIsSubmitting(true);
    try {
      const response = await apiClient.sendFeedback(interactionId, feedback.trim());
      
      if (response.error) {
        console.error('Failed to send feedback:', response.error);
        return;
      }

      setSubmitted(true);
      setShowFeedback(false);
      onFeedbackSent?.();
    } catch (error) {
      console.error('Error sending feedback:', error);
    } finally {
      setIsSubmitting(false);
    }
  };

  if (submitted) {
    return (
      <div className="text-xs text-green-600 flex items-center">
        <span className="mr-1">✓</span>
        Feedback sent
      </div>
    );
  }

  return (
    <div className="relative">
      <button
        onClick={() => setShowFeedback(!showFeedback)}
        className="text-xs text-gray-500 hover:text-gray-700 flex items-center"
      >
        <span className="mr-1">💬</span>
        Provide feedback
      </button>

      {showFeedback && (
        <div className="absolute top-full left-0 mt-2 bg-white border border-gray-200 rounded-lg shadow-lg p-4 w-80 z-10">
          <div className="mb-3">
            <label className="block text-sm font-medium text-gray-700 mb-2">
              How can this response be improved?
            </label>
            <textarea
              value={feedback}
              onChange={(e) => setFeedback(e.target.value)}
              placeholder="e.g., 'too long', 'use bullet points', 'need more detail'"
              className="w-full border border-gray-300 rounded px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              rows={3}
              maxLength={500}
            />
            <div className="text-xs text-gray-500 mt-1">
              {feedback.length}/500 characters
            </div>
          </div>
          
          <div className="flex justify-end space-x-2">
            <button
              onClick={() => setShowFeedback(false)}
              className="px-3 py-1 text-sm text-gray-600 hover:text-gray-800"
            >
              Cancel
            </button>
            <button
              onClick={handleSubmitFeedback}
              disabled={!feedback.trim() || isSubmitting}
              className="px-3 py-1 text-sm bg-blue-600 text-white rounded hover:bg-blue-700 disabled:opacity-50"
            >
              {isSubmitting ? 'Sending...' : 'Send'}
            </button>
          </div>
        </div>
      )}
    </div>
  );
}