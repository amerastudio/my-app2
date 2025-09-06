// Export types
export * from './types';

// Export storage
export * from './storage';

// Export API client
export * from './client';

// Export services
export * from './auth-service';
export * from './post-service';

// Export default configured instances
import { ApiClient, createApiClient } from './client';
import { AuthService } from './auth-service';
import { PostService } from './post-service';

export interface MyAppApiConfig {
  baseURL: string;
  timeout?: number;
}

export class MyAppApi {
  public readonly client: ApiClient;
  public readonly auth: AuthService;
  public readonly posts: PostService;

  constructor(config: MyAppApiConfig) {
    this.client = createApiClient({
      baseURL: config.baseURL,
      timeout: config.timeout,
    });
    
    this.auth = new AuthService(this.client);
    this.posts = new PostService(this.client);
  }

  // Convenience methods
  isAuthenticated(): boolean {
    return this.auth.isAuthenticated();
  }

  getToken(): string | null {
    return this.auth.getToken();
  }

  async logout(): Promise<void> {
    return this.auth.logout();
  }
}

// Factory function
export function createMyAppApi(config: MyAppApiConfig): MyAppApi {
  return new MyAppApi(config);
}

// Default configuration helper
export function getDefaultConfig(): MyAppApiConfig {
  const baseURL = 
    typeof window !== 'undefined' 
      ? window.location.origin.replace(/:\d+$/, ':8080') // Replace port with API port
      : 'http://localhost:8080';

  return {
    baseURL: `${baseURL}/api/v1`,
    timeout: 10000,
  };
}
