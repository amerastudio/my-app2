import { PrismaClient } from './generated/client'

const prisma = new PrismaClient()

async function main() {
  console.log('🌱 Seeding database...')

  // Create sample users
  const user1 = await prisma.user.create({
    data: {
      email: 'john@example.com',
      username: 'john_doe',
      password: '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewfmfULe.3qwQ8GS', // "password123"
      firstName: 'John',
      lastName: 'Doe',
    },
  })

  const user2 = await prisma.user.create({
    data: {
      email: 'jane@example.com',
      username: 'jane_smith',
      password: '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewfmfULe.3qwQ8GS', // "password123"
      firstName: 'Jane',
      lastName: 'Smith',
    },
  })

  // Create sample tags
  const techTag = await prisma.tag.create({
    data: { name: 'Technology' },
  })

  const jsTag = await prisma.tag.create({
    data: { name: 'JavaScript' },
  })

  const goTag = await prisma.tag.create({
    data: { name: 'Go' },
  })

  // Create sample posts
  const post1 = await prisma.post.create({
    data: {
      title: 'Getting Started with Go',
      content: 'Go is a powerful programming language developed by Google...',
      published: true,
      userId: user1.id,
      tags: {
        create: [
          { tag: { connect: { id: techTag.id } } },
          { tag: { connect: { id: goTag.id } } },
        ],
      },
    },
  })

  const post2 = await prisma.post.create({
    data: {
      title: 'Modern JavaScript Development',
      content: 'JavaScript has evolved significantly over the years...',
      published: true,
      userId: user2.id,
      tags: {
        create: [
          { tag: { connect: { id: techTag.id } } },
          { tag: { connect: { id: jsTag.id } } },
        ],
      },
    },
  })

  const post3 = await prisma.post.create({
    data: {
      title: 'Draft: Building REST APIs',
      content: 'This is a draft post about building REST APIs...',
      published: false,
      userId: user1.id,
      tags: {
        create: [{ tag: { connect: { id: techTag.id } } }],
      },
    },
  })

  console.log('✅ Seeding completed!')
  console.log(`Created ${await prisma.user.count()} users`)
  console.log(`Created ${await prisma.post.count()} posts`)
  console.log(`Created ${await prisma.tag.count()} tags`)
}

main()
  .catch((e) => {
    console.error('❌ Seeding failed:', e)
    process.exit(1)
  })
  .finally(async () => {
    await prisma.$disconnect()
  })
