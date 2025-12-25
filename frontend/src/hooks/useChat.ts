'use client';

import { useState, useCallback } from 'react';
import { ChatMessage, ChatResponse } from '@/types';
import { apiClient } from '@/lib/api';

export function useChat() {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [sessionId, setSessionId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const sendMessage = useCallback(async (content: string) => {
    if (!content.trim()) return;

    const userMessage: ChatMessage = {
      id: `user-${Date.now()}`,
      content: content.trim(),
      role: 'user',
      timestamp: new Date().toISOString(),
    };

    setMessages(prev => [...prev, userMessage]);
    setIsLoading(true);
    setError(null);

    try {
      const response = await apiClient.sendMessage(content.trim(), sessionId || undefined);
      
      if (response.error) {
        setError(response.error.message);
        return;
      }

      if (response.data) {
        const chatResponse = response.data as ChatResponse;
        
        // Update session ID if provided
        if (chatResponse.session_id) {
          setSessionId(chatResponse.session_id);
        }

        const assistantMessage: ChatMessage = {
          id: `assistant-${Date.now()}`,
          content: chatResponse.response,
          role: 'assistant',
          timestamp: new Date().toISOString(),
          adapted: chatResponse.adapted,
          adaptations_applied: chatResponse.adaptations_applied,
        };

        setMessages(prev => [...prev, assistantMessage]);
      }
    } catch (err) {
      console.error('Chat error:', err);
      setError('Failed to send message. Please try again.');
    } finally {
      setIsLoading(false);
    }
  }, [sessionId]);

  const clearChat = useCallback(() => {
    setMessages([]);
    setSessionId(null);
    setError(null);
  }, []);

  const retryLastMessage = useCallback(() => {
    const lastUserMessage = [...messages].reverse().find(m => m.role === 'user');
    if (lastUserMessage) {
      // Remove the last assistant message if it exists
      setMessages(prev => {
        const lastIndex = prev.length - 1;
        if (lastIndex >= 0 && prev[lastIndex].role === 'assistant') {
          return prev.slice(0, -1);
        }
        return prev;
      });
      
      sendMessage(lastUserMessage.content);
    }
  }, [messages, sendMessage]);

  return {
    messages,
    isLoading,
    error,
    sessionId,
    sendMessage,
    clearChat,
    retryLastMessage,
  };
}