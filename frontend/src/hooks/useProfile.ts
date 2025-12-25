'use client';

import { useState, useEffect, useCallback } from 'react';
import { CognitiveProfile } from '@/types';
import { apiClient } from '@/lib/api';

export function useProfile() {
  const [profile, setProfile] = useState<CognitiveProfile | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [isUpdating, setIsUpdating] = useState(false);

  const fetchProfile = useCallback(async () => {
    setIsLoading(true);
    setError(null);

    try {
      const response = await apiClient.getProfile();
      
      if (response.error) {
        setError(response.error.message);
        return;
      }

      if (response.data) {
        setProfile(response.data as CognitiveProfile);
      }
    } catch (err) {
      console.error('Profile fetch error:', err);
      setError('Failed to load profile data');
    } finally {
      setIsLoading(false);
    }
  }, []);

  const updateProfile = useCallback(async (updates: Partial<CognitiveProfile>): Promise<boolean> => {
    if (!profile) return false;

    setIsUpdating(true);
    setError(null);

    try {
      const response = await apiClient.updateProfile(updates);
      
      if (response.error) {
        setError(response.error.message);
        return false;
      }

      if (response.data) {
        setProfile(response.data.profile as CognitiveProfile);
        return true;
      }

      return false;
    } catch (err) {
      console.error('Profile update error:', err);
      setError('Failed to update profile');
      return false;
    } finally {
      setIsUpdating(false);
    }
  }, [profile]);

  useEffect(() => {
    fetchProfile();
  }, [fetchProfile]);

  return {
    profile,
    isLoading,
    error,
    isUpdating,
    updateProfile,
    refetchProfile: fetchProfile,
  };
}