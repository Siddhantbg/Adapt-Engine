'use client';

import React from 'react';
import { Layout } from "@/components/Layout";
import { ProtectedRoute } from "@/components/ProtectedRoute";
import { ProfileStats } from "@/components/ProfileStats";
import { PreferenceEditor } from "@/components/PreferenceEditor";
import { useProfile } from "@/hooks/useProfile";
import { useAuth } from "@/hooks/useAuth";

export default function ProfilePage() {
  const { user } = useAuth();
  const { profile, isLoading, error, isUpdating, updateProfile, refetchProfile } = useProfile();

  if (isLoading) {
    return (
      <ProtectedRoute>
        <Layout>
          <div className="p-6">
            <div className="max-w-4xl mx-auto">
              <div className="flex items-center justify-center py-12">
                <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
                <span className="ml-3 text-gray-600">Loading profile...</span>
              </div>
            </div>
          </div>
        </Layout>
      </ProtectedRoute>
    );
  }

  if (error) {
    return (
      <ProtectedRoute>
        <Layout>
          <div className="p-6">
            <div className="max-w-4xl mx-auto">
              <div className="bg-red-50 border border-red-200 rounded-lg p-6 text-center">
                <div className="text-red-600 mb-2">⚠️ Error Loading Profile</div>
                <div className="text-red-700 mb-4">{error}</div>
                <button
                  onClick={refetchProfile}
                  className="bg-red-600 text-white px-4 py-2 rounded-lg hover:bg-red-700"
                >
                  Try Again
                </button>
              </div>
            </div>
          </div>
        </Layout>
      </ProtectedRoute>
    );
  }

  if (!profile) {
    return (
      <ProtectedRoute>
        <Layout>
          <div className="p-6">
            <div className="max-w-4xl mx-auto">
              <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-6 text-center">
                <div className="text-yellow-600 mb-2">📋 No Profile Found</div>
                <div className="text-yellow-700 mb-4">
                  Your cognitive profile will be created after your first chat interaction.
                </div>
                <a
                  href="/chat"
                  className="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700"
                >
                  Start Chatting
                </a>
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
          <div className="max-w-4xl mx-auto space-y-6">
            {/* Header */}
            <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
              <div className="flex items-center justify-between">
                <div>
                  <h1 className="text-2xl font-bold text-gray-900">Profile</h1>
                  <p className="text-gray-600 mt-1">
                    Manage your AI personalization preferences
                  </p>
                </div>
                <div className="flex items-center space-x-3">
                  <div className="w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center">
                    <span className="text-blue-600 font-semibold">
                      {user?.name?.charAt(0).toUpperCase() || 'U'}
                    </span>
                  </div>
                  <div>
                    <div className="font-medium text-gray-900">{user?.name}</div>
                    <div className="text-sm text-gray-600">{user?.email}</div>
                  </div>
                </div>
              </div>
            </div>

            {/* Profile Statistics */}
            <ProfileStats profile={profile} />

            {/* Preference Editor */}
            <PreferenceEditor 
              profile={profile}
              onUpdate={updateProfile}
              isUpdating={isUpdating}
            />

            {/* Learning Progress */}
            <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
              <h2 className="text-lg font-semibold text-gray-900 mb-4">Learning Progress</h2>
              
              <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div className="space-y-3">
                  <h3 className="font-medium text-gray-900">Current Preferences</h3>
                  <div className="space-y-2">
                    <div className="flex justify-between">
                      <span className="text-gray-600">Length:</span>
                      <span className="font-medium capitalize">{profile.length_preference}</span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-gray-600">Structure:</span>
                      <span className="font-medium capitalize">{profile.structure_preference}</span>
                    </div>
                  </div>
                </div>
                
                <div className="space-y-3">
                  <h3 className="font-medium text-gray-900">Next Steps</h3>
                  <div className="text-sm text-gray-600 space-y-1">
                    {profile.interaction_count < 5 && (
                      <div>• Continue chatting to improve personalization</div>
                    )}
                    {profile.length_confidence < 0.5 && (
                      <div>• Provide feedback on response length</div>
                    )}
                    {profile.structure_confidence < 0.5 && (
                      <div>• Provide feedback on response format</div>
                    )}
                    {profile.length_confidence >= 0.7 && profile.structure_confidence >= 0.7 && (
                      <div>• Your preferences are well-learned! 🎉</div>
                    )}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </Layout>
    </ProtectedRoute>
  );
}