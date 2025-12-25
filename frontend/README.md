# User Personalization Engine - Frontend

This is the frontend interface for the User Personalization Engine, built with Next.js 15, TypeScript, and Tailwind CSS.

## Features

- **Modern UI**: Clean, responsive interface built with Tailwind CSS
- **Type Safety**: Full TypeScript support for better development experience
- **Authentication**: Google OAuth integration with JWT token management
- **Real-time Chat**: Interactive chat interface with personalized responses
- **Profile Management**: User preference viewing and editing
- **Responsive Design**: Works seamlessly on desktop and mobile devices

## Getting Started

### Prerequisites

- Node.js 18+ 
- npm or yarn

### Installation

1. Install dependencies:
```bash
npm install
```

2. Copy environment variables:
```bash
cp .env.example .env.local
```

3. Update environment variables in `.env.local`:
   - Set `NEXT_PUBLIC_API_URL` to your backend API URL
   - Set `NEXT_PUBLIC_GOOGLE_CLIENT_ID` to your Google OAuth client ID

### Development

Run the development server:

```bash
npm run dev
```

Open [http://localhost:3000](http://localhost:3000) in your browser.

### Building for Production

```bash
npm run build
npm start
```

## Project Structure

```
src/
├── app/                 # Next.js App Router pages
│   ├── chat/           # Chat interface page
│   ├── profile/        # Profile management page
│   └── layout.tsx      # Root layout
├── components/         # Reusable UI components
│   ├── Layout.tsx      # Main layout wrapper
│   ├── Header.tsx      # Navigation header
│   └── Sidebar.tsx     # Navigation sidebar
├── lib/                # Utility libraries
│   ├── api.ts          # API client
│   ├── auth.ts         # Authentication utilities
│   └── config.ts       # App configuration
├── types/              # TypeScript type definitions
│   └── index.ts        # Shared types
└── hooks/              # Custom React hooks
```

## API Integration

The frontend communicates with the Go backend API through:

- **Authentication**: Google OAuth flow with JWT tokens
- **Chat**: Real-time messaging with personalized responses
- **Profile**: Cognitive profile viewing and management
- **Feedback**: User feedback collection for preference learning

## Technologies Used

- **Next.js 15**: React framework with App Router
- **TypeScript**: Type-safe JavaScript
- **Tailwind CSS**: Utility-first CSS framework
- **React**: UI library
- **Google OAuth**: Authentication provider