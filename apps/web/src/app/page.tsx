import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import Link from 'next/link'

export default function HomePage() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 flex items-center justify-center p-4">
      <div className="max-w-4xl mx-auto text-center space-y-8">
        <div className="space-y-4">
          <h1 className="text-6xl font-bold bg-gradient-to-r from-blue-600 to-purple-600 bg-clip-text text-transparent">
            My App
          </h1>
          <p className="text-xl text-gray-600 max-w-2xl mx-auto">
            A modern full-stack application built with Go backend, Next.js frontend, and native mobile apps.
          </p>
        </div>

        <div className="grid md:grid-cols-3 gap-6 mt-12">
          <Card className="hover:shadow-lg transition-shadow">
            <CardHeader>
              <CardTitle className="flex items-center space-x-2">
                <span className="text-2xl">🚀</span>
                <span>Backend</span>
              </CardTitle>
              <CardDescription>
                Go + Fiber + PostgreSQL + Redis
              </CardDescription>
            </CardHeader>
            <CardContent>
              <p className="text-sm text-gray-600">
                RESTful API with JWT authentication, CRUD operations, and real-time features.
              </p>
            </CardContent>
          </Card>

          <Card className="hover:shadow-lg transition-shadow">
            <CardHeader>
              <CardTitle className="flex items-center space-x-2">
                <span className="text-2xl">⚛️</span>
                <span>Web Frontend</span>
              </CardTitle>
              <CardDescription>
                Next.js 15 + React + TypeScript
              </CardDescription>
            </CardHeader>
            <CardContent>
              <p className="text-sm text-gray-600">
                Modern web interface with TanStack Query, Zustand, and Shadcn/ui components.
              </p>
            </CardContent>
          </Card>

          <Card className="hover:shadow-lg transition-shadow">
            <CardHeader>
              <CardTitle className="flex items-center space-x-2">
                <span className="text-2xl">📱</span>
                <span>Mobile Apps</span>
              </CardTitle>
              <CardDescription>
                Kotlin + Swift Native
              </CardDescription>
            </CardHeader>
            <CardContent>
              <p className="text-sm text-gray-600">
                Native mobile applications for Android and iOS with shared API client.
              </p>
            </CardContent>
          </Card>
        </div>

        <div className="flex flex-col sm:flex-row gap-4 justify-center mt-12">
          <Button asChild size="lg" className="bg-blue-600 hover:bg-blue-700">
            <Link href="/login">
              Get Started
            </Link>
          </Button>
          <Button asChild variant="outline" size="lg">
            <Link href="/posts">
              View Posts
            </Link>
          </Button>
        </div>

        <div className="mt-16 p-6 bg-white/50 rounded-lg backdrop-blur-sm">
          <h2 className="text-2xl font-semibold mb-4">Features</h2>
          <div className="grid md:grid-cols-2 gap-4 text-left">
            <div className="space-y-2">
              <h3 className="font-medium">🔐 Authentication</h3>
              <p className="text-sm text-gray-600">JWT-based auth with register/login</p>
            </div>
            <div className="space-y-2">
              <h3 className="font-medium">📝 Post Management</h3>
              <p className="text-sm text-gray-600">Create, edit, and manage blog posts</p>
            </div>
            <div className="space-y-2">
              <h3 className="font-medium">🏷️ Tagging System</h3>
              <p className="text-sm text-gray-600">Organize posts with tags</p>
            </div>
            <div className="space-y-2">
              <h3 className="font-medium">📊 Real-time Data</h3>
              <p className="text-sm text-gray-600">Live updates with TanStack Query</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
