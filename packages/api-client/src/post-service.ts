import { ApiClient } from './client';
import {
  Post,
  CreatePostRequest,
  UpdatePostRequest,
  PostsQuery,
  PaginatedResponse,
} from './types';

export class PostService {
  constructor(private apiClient: ApiClient) {}

  async getPosts(query?: PostsQuery): Promise<PaginatedResponse<Post>> {
    return this.apiClient.get<PaginatedResponse<Post>>('/posts', {
      params: query,
    });
  }

  async getPost(id: string): Promise<Post> {
    return this.apiClient.get<Post>(`/posts/${id}`);
  }

  async createPost(data: CreatePostRequest): Promise<Post> {
    return this.apiClient.post<Post>('/posts', data);
  }

  async updatePost(id: string, data: UpdatePostRequest): Promise<Post> {
    return this.apiClient.put<Post>(`/posts/${id}`, data);
  }

  async deletePost(id: string): Promise<void> {
    return this.apiClient.delete(`/posts/${id}`);
  }

  async getUserPosts(userId: string, query?: Omit<PostsQuery, 'userId'>): Promise<PaginatedResponse<Post>> {
    return this.getPosts({ ...query, userId });
  }

  async getPublishedPosts(query?: Omit<PostsQuery, 'published'>): Promise<PaginatedResponse<Post>> {
    return this.getPosts({ ...query, published: true });
  }

  async getDraftPosts(query?: Omit<PostsQuery, 'published'>): Promise<PaginatedResponse<Post>> {
    return this.getPosts({ ...query, published: false });
  }

  async searchPosts(searchTerm: string, query?: Omit<PostsQuery, 'search'>): Promise<PaginatedResponse<Post>> {
    return this.getPosts({ ...query, search: searchTerm });
  }

  async getPostsByTags(tags: string[], query?: Omit<PostsQuery, 'tags'>): Promise<PaginatedResponse<Post>> {
    return this.getPosts({ ...query, tags });
  }
}
