/** @type {import('next').NextConfig} */
const nextConfig = {
  experimental: {
    
  },
  transpilePackages: ['@my-app/api-client'],
  images: {
    domains: ['localhost'],
  },
  env: {
    NEXT_PUBLIC_API_URL: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1',
  },
  // Add any other configuration options
}

module.exports = nextConfig
