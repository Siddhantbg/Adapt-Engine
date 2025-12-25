import React from 'react';
import { ChatMessage as ChatMessageType } from '@/types';

interface ChatMessageProps {
  message: ChatMessageType;
}

export function ChatMessage({ message }: ChatMessageProps) {
  const isUser = message.role === 'user';
  
  return (
    <div className={`flex ${isUser ? 'justify-end' : 'justify-start'} mb-4`}>
      <div className={`max-w-3xl ${isUser ? 'order-2' : 'order-1'}`}>
        <div
          className={`px-4 py-3 rounded-lg ${
            isUser
              ? 'bg-blue-600 text-white'
              : 'bg-gray-100 text-gray-900 border border-gray-200'
          }`}
        >
          <div className="whitespace-pre-wrap">{message.content}</div>
          
          {/* Show adaptation indicators for assistant messages */}
          {!isUser && message.adapted && message.adaptations_applied && (
            <div className="mt-2 pt-2 border-t border-gray-200">
              <div className="flex items-center text-xs text-gray-500">
                <span className="mr-2">🎯</span>
                <span>Adapted: {message.adaptations_applied.join(', ')}</span>
              </div>
            </div>
          )}
        </div>
        
        <div className={`text-xs text-gray-500 mt-1 ${isUser ? 'text-right' : 'text-left'}`}>
          {new Date(message.timestamp).toLocaleTimeString()}
        </div>
      </div>
      
      {/* Avatar */}
      <div className={`w-8 h-8 rounded-full flex items-center justify-center ${
        isUser ? 'order-1 mr-3 bg-blue-600' : 'order-2 ml-3 bg-gray-300'
      }`}>
        <span className="text-sm font-medium text-white">
          {isUser ? 'U' : 'AI'}
        </span>
      </div>
    </div>
  );
}