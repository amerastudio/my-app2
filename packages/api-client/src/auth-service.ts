import { ApiClient } from './client';
import {
  User,
  RegisterRequest,
  LoginRequest,
  AuthResponse,
} from './types';

export class AuthService {
  constructor(private apiClient: ApiClient) {}

  async register(data: RegisterRequest): Promise<AuthResponse> {
    const response = await this.apiClient.post<AuthResponse>('/auth/register', data);
    
    // Automatically store the token
    this.apiClient.setToken(response.token);
    
    return response;
  }

  async login(data: LoginRequest): Promise<AuthResponse> {
    const response = await this.apiClient.post<AuthResponse>('/auth/login', data);
    
    // Automatically store the token
    this.apiClient.setToken(response.token);
    
    return response;
  }

  async logout(): Promise<void> {
    try {
      await this.apiClient.post('/auth/logout');
    } finally {
      // Always clear token, even if logout request fails
      this.apiClient.clearToken();
    }
  }

  async getCurrentUser(): Promise<User> {
    return this.apiClient.get<User>('/auth/me');
  }

  async refreshToken(): Promise<AuthResponse> {
    const response = await this.apiClient.post<AuthResponse>('/auth/refresh');
    
    // Update stored token
    this.apiClient.setToken(response.token);
    
    return response;
  }

  isAuthenticated(): boolean {
    return this.apiClient.isAuthenticated();
  }

  getToken(): string | null {
    return this.apiClient.getToken();
  }
}
