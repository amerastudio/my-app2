// Base Types
export interface BaseEntity {
  id: string;
  createdAt: string;
  updatedAt: string;
}

// User Types
export interface User extends BaseEntity {
  email: string;
  username: string;
  firstName: string;
  lastName: string;
  avatar?: string;
  isActive: boolean;
}

export interface RegisterRequest {
  email: string;
  username: string;
  password: string;
  firstName: string;
  lastName: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface AuthResponse {
  user: User;
  token: string;
}

// Post Types
export interface Tag {
  id: string;
  name: string;
}

export interface Post extends BaseEntity {
  title: string;
  content: string;
  published: boolean;
  user: User;
  tags: Tag[];
}

export interface CreatePostRequest {
  title: string;
  content: string;
  published?: boolean;
  tags?: string[];
}

export interface UpdatePostRequest {
  title?: string;
  content?: string;
  published?: boolean;
  tags?: string[];
}

// API Response Types
export interface PaginatedResponse<T> {
  data: T[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}

export interface ErrorResponse {
  error: string;
  message: string;
  details?: Record<string, any>;
}

// Query Parameters
export interface PostsQuery {
  page?: number;
  limit?: number;
  published?: boolean;
  search?: string;
  userId?: string;
  tags?: string[];
}

export interface PaginationParams {
  page?: number;
  limit?: number;
}

// API Client Types
export interface ApiClientConfig {
  baseURL: string;
  timeout?: number;
  headers?: Record<string, string>;
}

export interface RequestConfig {
  headers?: Record<string, string>;
  params?: Record<string, any>;
  timeout?: number;
}

// Auth Storage Types
export interface AuthTokens {
  accessToken: string;
  refreshToken?: string;
}

export interface StorageAdapter {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
  clear(): void;
}
