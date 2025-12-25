'use client';

import React, { useEffect, useRef } from 'react';
import { Layout } from "@/components/Layout";
import { ProtectedRoute } from "@/components/ProtectedRoute";
import { ChatMessage } from "@/components/ChatMessage";
import { ChatInput } from "@/components/ChatInput";
import { FeedbackButton } from "@/components/FeedbackButton";
import { TypingIndicator } from "@/components/TypingIndicator";
import { useChat } from "@/hooks/useChat";

export default function ChatPage() {
  const { messages, isLoading, error, sendMessage, clearChat, retryLastMessage } = useChat();
  const messagesEndRef = useRef<HTMLDivElement>(null);

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  return (
    <ProtectedRoute>
      <Layout>
        <div className="h-screen flex flex-col">
          {/* Chat Header */}
          <div className="bg-white border-b border-gray-200 px-6 py-4">
            <div className="flex justify-between items-center">
              <div>
                <h1 className="text-xl font-semibold text-gray-900">Chat</h1>
                <p className="text-sm text-gray-600">
                  Your AI assistant learns your preferences automatically
                </p>
              </div>
              <div className="flex space-x-2">
                {error && (
                  <button
                    onClick={retryLastMessage}
                    className="px-3 py-1 text-sm bg-yellow-100 text-yellow-800 rounded-lg hover:bg-yellow-200"
                  >
                    Retry
                  </button>
                )}
                <button
                  onClick={clearChat}
                  className="px-3 py-1 text-sm bg-gray-100 text-gray-700 rounded-lg hover:bg-gray-200"
                >
                  Clear Chat
                </button>
              </div>
            </div>
          </div>

          {/* Error Banner */}
          {error && (
            <div className="bg-red-50 border-b border-red-200 px-6 py-3">
              <div className="flex items-center">
                <span className="text-red-600 mr-2">⚠️</span>
                <span className="text-red-700 text-sm">{error}</span>
              </div>
            </div>
          )}

          {/* Messages Area */}
          <div className="flex-1 overflow-y-auto bg-gray-50">
            <div className="max-w-4xl mx-auto px-6 py-6">
              {messages.length === 0 ? (
                <div className="text-center py-12">
                  <div className="w-16 h-16 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-4">
                    <span className="text-blue-600 text-2xl">💬</span>
                  </div>
                  <h3 className="text-lg font-medium text-gray-900 mb-2">
                    Start a conversation
                  </h3>
                  <p className="text-gray-600 max-w-md mx-auto">
                    Ask me anything! I'll learn your preferences and adapt my responses 
                    to match your preferred style and format.
                  </p>
                  <div className="mt-6 grid grid-cols-1 md:grid-cols-2 gap-3 max-w-2xl mx-auto">
                    <button
                      onClick={() => sendMessage("Explain quantum computing")}
                      className="p-3 text-left bg-white border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
                    >
                      <div className="font-medium text-gray-900">Explain quantum computing</div>
                      <div className="text-sm text-gray-600">Learn about quantum mechanics</div>
                    </button>
                    <button
                      onClick={() => sendMessage("How do I learn React?")}
                      className="p-3 text-left bg-white border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
                    >
                      <div className="font-medium text-gray-900">How do I learn React?</div>
                      <div className="text-sm text-gray-600">Get learning recommendations</div>
                    </button>
                    <button
                      onClick={() => sendMessage("What's the weather like today?")}
                      className="p-3 text-left bg-white border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
                    >
                      <div className="font-medium text-gray-900">What's the weather like?</div>
                      <div className="text-sm text-gray-600">Ask about current conditions</div>
                    </button>
                    <button
                      onClick={() => sendMessage("Help me plan a vacation")}
                      className="p-3 text-left bg-white border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
                    >
                      <div className="font-medium text-gray-900">Plan a vacation</div>
                      <div className="text-sm text-gray-600">Get travel suggestions</div>
                    </button>
                  </div>
                </div>
              ) : (
                <div className="space-y-6">
                  {messages.map((message) => (
                    <div key={message.id}>
                      <ChatMessage message={message} />
                      {/* Add feedback button for assistant messages */}
                      {message.role === 'assistant' && (
                        <div className="flex justify-start ml-11 mt-2">
                          <FeedbackButton 
                            interactionId={message.id}
                            onFeedbackSent={() => {
                              // Could show a toast notification here
                              console.log('Feedback sent for message:', message.id);
                            }}
                          />
                        </div>
                      )}
                    </div>
                  ))}
                  
                  {/* Show typing indicator when loading */}
                  {isLoading && <TypingIndicator />}
                  
                  <div ref={messagesEndRef} />
                </div>
              )}
            </div>
          </div>

          {/* Chat Input */}
          <ChatInput 
            onSendMessage={sendMessage}
            isLoading={isLoading}
            disabled={!!error}
          />
        </div>
      </Layout>
    </ProtectedRoute>
  );
}