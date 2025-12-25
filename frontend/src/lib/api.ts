import { ApiResponse, LoginResponse, CognitiveProfile, ProfileUpdateResponse } from '@/types';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1';

class ApiClient {
  private baseUrl: string;

  constructor(baseUrl: string = API_BASE_URL) {
    this.baseUrl = baseUrl;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<ApiResponse<T>> {
    const url = `${this.baseUrl}${endpoint}`;
    
    const config: RequestInit = {
      headers: {
        'Content-Type': 'application/json',
        ...options.headers,
      },
      ...options,
    };

    // Add auth token if available
    const token = this.getAuthToken();
    if (token) {
      config.headers = {
        ...config.headers,
        Authorization: `Bearer ${token}`,
      };
    }

    try {
      const response = await fetch(url, config);
      const data = await response.json();

      if (!response.ok) {
        return {
          error: {
            code: data.code || 'UNKNOWN_ERROR',
            message: data.message || 'An error occurred',
            details: data.details,
          },
        };
      }

      return { data };
    } catch (error) {
      return {
        error: {
          code: 'NETWORK_ERROR',
          message: 'Failed to connect to the server',
          details: error,
        },
      };
    }
  }

  private getAuthToken(): string | null {
    if (typeof window === 'undefined') return null;
    return localStorage.getItem('auth_token');
  }

  // Auth methods
  async login(googleToken: string): Promise<ApiResponse<LoginResponse>> {
    return this.request<LoginResponse>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ google_token: googleToken }),
    });
  }

  // Chat methods
  async sendMessage(message: string, sessionId?: string) {
    return this.request('/chat', {
      method: 'POST',
      body: JSON.stringify({ message, session_id: sessionId }),
    });
  }

  // Profile methods
  async getProfile(): Promise<ApiResponse<CognitiveProfile>> {
    return this.request<CognitiveProfile>('/profile');
  }

  async updateProfile(updates: Partial<CognitiveProfile>): Promise<ApiResponse<ProfileUpdateResponse>> {
    return this.request<ProfileUpdateResponse>('/profile', {
      method: 'PUT',
      body: JSON.stringify(updates),
    });
  }

  // Feedback methods
  async sendFeedback(interactionId: string, feedback: string, feedbackType?: string) {
    return this.request('/feedback', {
      method: 'POST',
      body: JSON.stringify({
        interaction_id: interactionId,
        feedback,
        feedback_type: feedbackType,
      }),
    });
  }

  // Metrics methods
  async getMetrics() {
    return this.request('/metrics');
  }
}

export const apiClient = new ApiClient();