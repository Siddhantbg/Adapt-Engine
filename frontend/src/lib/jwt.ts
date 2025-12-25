export interface JWTPayload {
  sub: string; // user ID
  email: string;
  name: string;
  exp: number; // expiration timestamp
  iat: number; // issued at timestamp
}

export class JWTManager {
  static decodeToken(token: string): JWTPayload | null {
    try {
      const parts = token.split('.');
      if (parts.length !== 3) {
        return null;
      }

      const payload = parts[1];
      const decoded = atob(payload.replace(/-/g, '+').replace(/_/g, '/'));
      return JSON.parse(decoded) as JWTPayload;
    } catch (error) {
      console.error('Failed to decode JWT token:', error);
      return null;
    }
  }

  static isTokenExpired(token: string): boolean {
    const payload = this.decodeToken(token);
    if (!payload) {
      return true;
    }

    const currentTime = Math.floor(Date.now() / 1000);
    return payload.exp < currentTime;
  }

  static getTokenExpirationTime(token: string): Date | null {
    const payload = this.decodeToken(token);
    if (!payload) {
      return null;
    }

    return new Date(payload.exp * 1000);
  }
}