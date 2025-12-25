import React from 'react';

export function TypingIndicator() {
  return (
    <div className="flex justify-start mb-4">
      <div className="max-w-3xl order-1">
        <div className="bg-gray-100 text-gray-900 border border-gray-200 px-4 py-3 rounded-lg">
          <div className="flex items-center space-x-1">
            <span className="text-sm text-gray-600">AI is typing</span>
            <div className="flex space-x-1">
              <div className="w-2 h-2 bg-gray-400 rounded-full animate-bounce"></div>
              <div className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '0.1s' }}></div>
              <div className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '0.2s' }}></div>
            </div>
          </div>
        </div>
      </div>
      
      {/* AI Avatar */}
      <div className="w-8 h-8 rounded-full flex items-center justify-center order-2 ml-3 bg-gray-300">
        <span className="text-sm font-medium text-white">AI</span>
      </div>
    </div>
  );
}