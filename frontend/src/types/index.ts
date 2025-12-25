// User and Authentication Types
export interface User {
  id: string;
  google_id: string;
  email: string;
  name: string;
  created_at: string;
  updated_at: string;
}

// Cognitive Profile Types
export interface CognitiveProfile {
  user_id: string;
  length_preference: 'short' | 'medium' | 'long';
  structure_preference: 'bullets' | 'prose' | 'mixed';
  length_confidence: number; // 0.0-1.0
  structure_confidence: number; // 0.0-1.0
  interaction_count: number;
  last_updated: string;
  created_at: string;
}

// Chat and Interaction Types
export interface ChatMessage {
  id: string;
  content: string;
  role: 'user' | 'assistant';
  timestamp: string;
  adapted?: boolean;
  adaptations_applied?: string[];
}

export interface ChatRequest {
  message: string;
  session_id?: string;
}

export interface ChatResponse {
  response: string;
  adapted: boolean;
  adaptations_applied: string[];
  session_id: string;
  response_time_ms: number;
}

// Feedback Types
export interface FeedbackRequest {
  interaction_id: string;
  feedback: string;
  feedback_type?: 'length' | 'structure' | 'clarity';
}

export interface FeedbackResponse {
  recorded: boolean;
  feedback_type: string;
  profile_updated: boolean;
}

// Auth Response Types
export interface LoginResponse {
  token: string;
  user: User;
}

// Profile Response Types
export interface ProfileUpdateResponse {
  updated: boolean;
  profile: CognitiveProfile;
}

// API Response Types
export interface ApiResponse<T> {
  data?: T;
  error?: {
    code: string;
    message: string;
    details?: any;
  };
}

// Metrics Types
export interface Metrics {
  total_users: number;
  avg_reprompt_rate: number;
  reprompt_rate_trend: number;
  feedback_categories: {
    length: number;
    structure: number;
    clarity: number;
  };
}