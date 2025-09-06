import { StorageAdapter } from './types';

// Browser Storage Implementation
export class BrowserStorageAdapter implements StorageAdapter {
  private storage: Storage;

  constructor(storage: Storage = localStorage) {
    this.storage = storage;
  }

  getItem(key: string): string | null {
    try {
      return this.storage.getItem(key);
    } catch (error) {
      console.warn('Storage getItem failed:', error);
      return null;
    }
  }

  setItem(key: string, value: string): void {
    try {
      this.storage.setItem(key, value);
    } catch (error) {
      console.warn('Storage setItem failed:', error);
    }
  }

  removeItem(key: string): void {
    try {
      this.storage.removeItem(key);
    } catch (error) {
      console.warn('Storage removeItem failed:', error);
    }
  }

  clear(): void {
    try {
      this.storage.clear();
    } catch (error) {
      console.warn('Storage clear failed:', error);
    }
  }
}

// Memory Storage Implementation (for SSR/Node.js)
export class MemoryStorageAdapter implements StorageAdapter {
  private storage: Map<string, string> = new Map();

  getItem(key: string): string | null {
    return this.storage.get(key) || null;
  }

  setItem(key: string, value: string): void {
    this.storage.set(key, value);
  }

  removeItem(key: string): void {
    this.storage.delete(key);
  }

  clear(): void {
    this.storage.clear();
  }
}

// Storage Factory
export function createStorageAdapter(): StorageAdapter {
  // Check if we're in a browser environment
  if (typeof window !== 'undefined' && window.localStorage) {
    return new BrowserStorageAdapter();
  }
  
  // Fallback to memory storage for SSR
  return new MemoryStorageAdapter();
}
