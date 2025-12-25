'use client';

import Link from "next/link";
import { Layout } from "@/components/Layout";
import { useAuth } from "@/hooks/useAuth";

export default function Home() {
  const { isAuthenticated, user, isLoading } = useAuth();

  if (isLoading) {
    return (
      <Layout showSidebar={false}>
        <div className="min-h-screen flex items-center justify-center">
          <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        </div>
      </Layout>
    );
  }

  return (
    <Layout showSidebar={false}>
      <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-50 to-indigo-100">
        <div className="max-w-4xl mx-auto px-6 py-12 text-center">
          <div className="mb-8">
            <div className="w-20 h-20 bg-blue-600 rounded-2xl flex items-center justify-center mx-auto mb-6">
              <span className="text-white font-bold text-2xl">PE</span>
            </div>
            <h1 className="text-5xl font-bold text-gray-900 mb-4">
              User Personalization Engine
            </h1>
            {isAuthenticated ? (
              <p className="text-xl text-gray-600 mb-8 max-w-2xl mx-auto">
                Welcome back, {user?.name}! Your AI assistant is ready to provide 
                personalized responses based on your preferences.
              </p>
            ) : (
              <p className="text-xl text-gray-600 mb-8 max-w-2xl mx-auto">
                An adaptive AI response system that learns your preferences and automatically 
                adjusts responses to match your preferred style and format.
              </p>
            )}
          </div>

          <div className="grid md:grid-cols-3 gap-6 mb-12">
            <div className="bg-white p-6 rounded-xl shadow-sm border border-gray-200">
              <div className="text-3xl mb-4">🧠</div>
              <h3 className="text-lg font-semibold text-gray-900 mb-2">
                Learns Your Style
              </h3>
              <p className="text-gray-600 text-sm">
                Observes your interaction patterns and builds a cognitive profile 
                of your preferences.
              </p>
            </div>
            
            <div className="bg-white p-6 rounded-xl shadow-sm border border-gray-200">
              <div className="text-3xl mb-4">⚡</div>
              <h3 className="text-lg font-semibold text-gray-900 mb-2">
                Reduces Re-prompting
              </h3>
              <p className="text-gray-600 text-sm">
                Automatically adapts responses to your preferred length and format, 
                eliminating repetitive instructions.
              </p>
            </div>
            
            <div className="bg-white p-6 rounded-xl shadow-sm border border-gray-200">
              <div className="text-3xl mb-4">🎯</div>
              <h3 className="text-lg font-semibold text-gray-900 mb-2">
                Personalized Experience
              </h3>
              <p className="text-gray-600 text-sm">
                Delivers responses tailored to your cognitive preferences for 
                optimal information consumption.
              </p>
            </div>
          </div>

          <div className="flex flex-col sm:flex-row gap-4 justify-center">
            {isAuthenticated ? (
              <>
                <Link
                  href="/chat"
                  className="bg-blue-600 text-white px-8 py-3 rounded-lg font-medium hover:bg-blue-700 transition-colors"
                >
                  Continue Chatting
                </Link>
                <Link
                  href="/profile"
                  className="bg-white text-gray-700 px-8 py-3 rounded-lg font-medium border border-gray-300 hover:bg-gray-50 transition-colors"
                >
                  View Profile
                </Link>
              </>
            ) : (
              <>
                <Link
                  href="/login"
                  className="bg-blue-600 text-white px-8 py-3 rounded-lg font-medium hover:bg-blue-700 transition-colors"
                >
                  Get Started
                </Link>
                <Link
                  href="/login"
                  className="bg-white text-gray-700 px-8 py-3 rounded-lg font-medium border border-gray-300 hover:bg-gray-50 transition-colors"
                >
                  Sign In
                </Link>
              </>
            )}
          </div>
        </div>
      </div>
    </Layout>
  );
}
