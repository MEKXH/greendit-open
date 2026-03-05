# Greendit Web Frontend

[English](./README.en.md) | [中文](./README.md)

<div align="center">

![Greendit Logo](https://img.shields.io/badge/Greendit-Forum-4ade80?style=for-the-badge&logo=vue.js&logoColor=white)

A modern Reddit-like forum frontend application built with Vue 3 + TypeScript

[![Vue.js](https://img.shields.io/badge/Vue.js-3.5.28-4FC08D?style=flat&logo=vue.js&logoColor=white)](https://vuejs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.9.3-3178C6?style=flat&logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-7.3.1-646CFF?style=flat&logo=vite&logoColor=white)](https://vitejs.dev/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-4.1.18-38B2AC?style=flat&logo=tailwind-css&logoColor=white)](https://tailwindcss.com/)
[![Pinia](https://img.shields.io/badge/Pinia-3.0.4-FFD859?style=flat&logo=vue.js&logoColor=white)](https://pinia.vuejs.org/)
[![Reka UI](https://img.shields.io/badge/Reka_UI-2.8.0-000000?style=flat&logo=vuedotjs&logoColor=white)](https://reka-ui.com/)
[![shadcn-vue](https://img.shields.io/badge/shadcn--vue-inspired-blue?style=flat&logo=vuedotjs&logoColor=white)](https://shadcn-vue.com/)

</div>

## 📖 Project Overview

Greendit is a fully-featured Reddit-like forum frontend application with a soothing light green theme, providing a modern user experience. Built with Vue 3 Composition API, TypeScript, and Tailwind CSS, the project emphasizes high maintainability and extensibility.

### 🌟 Key Features

- 🌿 **Light Green Theme** - Eye-friendly OKLCH green color system
- 🌙 **Dark Mode** - Full dark theme support
- 📱 **Responsive Design** - Perfect adaptation for desktop and mobile
- 🛠️ **Modern Tech Stack** - Vue 3 + TypeScript + Vite
- 🔒 **Complete Auth** - Login, registration, password reset, JWT dual-token
- 💬 **Community** - Posts, nested comments, voting, subscriptions
- ⚡ **Real-time Messaging** - WebSocket private messages with revocation
- 🔔 **Notifications** - Real-time push notifications and management

## 🚀 Quick Start

### Prerequisites

- Node.js >= 18.0.0
- pnpm >= 10.0.0

### Installation & Development

```bash
# Clone the repository
git clone <repository-url>
cd greendit-web

# Install dependencies
pnpm install

# Start development server
pnpm dev

# Build for production
pnpm build

# Preview production build
pnpm preview
```

The application will be available at `http://localhost:5173`

## 🏗️ Project Structure

```
src/
├── api/                 # API layer (Axios + JWT auto-refresh)
│   ├── client.ts        # Axios instance (JWT injection, 401 auto-refresh)
│   ├── auth.ts          # Auth API
│   ├── post.ts          # Post API
│   ├── comment.ts       # Comment API
│   ├── community.ts     # Community API
│   ├── message.ts       # Message API
│   ├── notification.ts  # Notification API
│   ├── upload.ts        # Upload API
│   ├── tag.ts           # Tag API
│   ├── bot.ts           # Bot API
│   └── admin.ts         # Admin API
├── stores/              # Pinia state management (5 stores)
│   ├── auth.ts          # Auth state (JWT token management)
│   ├── post.ts          # Post caching & optimistic updates
│   ├── community.ts     # Community data
│   ├── notification.ts  # Notification state
│   └── theme.ts         # Theme toggle (light/dark)
├── composables/         # Composable functions (~18)
│   ├── useMobile.ts     # Mobile detection
│   ├── useToast.ts      # Toast notifications
│   └── usePerformanceOptimization.ts
├── components/          # Reusable components
│   ├── layout/          # Layout (Header, Sidebar, Footer)
│   ├── ui/              # shadcn-vue UI components
│   ├── PostCard.vue     # Post card
│   ├── CommentItem.vue  # Comment component
│   ├── MarkdownRenderer.vue
│   └── ContentBlockRenderer.vue
├── views/               # Page components (20+ pages)
│   ├── auth/            # Auth pages (Login, Register, ForgotPassword)
│   ├── Home.vue         # Home feed
│   ├── Hot.vue / New.vue # Hot/New posts
│   ├── Community.vue    # Community detail
│   ├── Post.vue         # Post detail
│   ├── Messages.vue     # Real-time messaging
│   ├── Notifications.vue # Notification center
│   ├── Settings.vue     # User settings
│   ├── admin/           # Admin dashboard
│   └── ...
├── router/              # Vue Router (lazy-loading + auth guards)
├── types/               # TypeScript type definitions
│   ├── api.ts           # Backend DTO types
│   └── entities.ts      # Frontend entity types
├── layouts/             # Page layouts
├── lib/                 # Shared logic
└── utils/               # Utility functions
    ├── typeConverters.ts # DTO ↔ Entity conversion
    └── logger.ts        # Logging utility
```

## 🎯 Features

#### 👤 User System
- Login / Register / Forgot Password, JWT dual-token auto-refresh
- User profiles, karma scoring, privacy settings, follow/followers

#### 🏛️ Communities
- Browse, create, and subscribe to communities
- Post creation (text/image/link/poll), Markdown rendering
- Infinite nested comment trees, voting system, post saving

#### 💬 Real-time Messaging
- WebSocket private messaging with read/unread status
- 2-minute message revocation, online presence tracking

#### 🔔 Notifications
- System broadcasts, upvote/reply/follow interaction notifications
- Bulk read/delete, notification preference settings

#### 🌙 Theme & UX
- Light green OKLCH eye-friendly theme + full dark mode
- Responsive design with deep mobile optimization
- Code splitting & lazy loading for performance

## 🎨 Design System

### Theme Colors

#### Light Theme
- **Primary**: `oklch(0.55 0.18 142.3)` - Fresh green
- **Background**: `oklch(0.98 0.01 142.3)` - Light green background
- **Accent**: `oklch(0.92 0.03 142.3)` - Light green accent

#### Dark Theme
- Consistent green tones adapted for dark backgrounds
- Optimized contrast for accessibility

### Component Features

- Rounded design (`border-radius: 0.625rem`)
- Soft shadow effects
- Smooth transition animations
- Intuitive interaction feedback

## 🛠️ Development Guide

### Technology Stack Details

| Technology   | Version | Purpose                                       |
| ------------ | ------- | --------------------------------------------- |
| Vue.js       | 3.5.28  | Reactive frontend framework                   |
| TypeScript   | 5.9.3   | Type-safe JavaScript                          |
| Vite         | 7.3.1   | Fast build tool                               |
| Vue Router   | 5.0.2   | Single page application routing               |
| Pinia        | 3.0.4   | Modern state management                       |
| Tailwind CSS | 4.1.18  | Atomic CSS framework (OKLCH color space)      |
| Reka UI      | 2.8.0   | High-quality UI components (shadcn-vue style) |
| Lucide Vue   | 0.564.0 | Modern icon library                           |
| Axios        | 1.13.5  | HTTP client                                   |
| Marked       | 17.0.2  | Markdown parser                               |
| Highlight.js | 11.11.1 | Code syntax highlighting                      |
| VueUse       | 14.2.1  | Vue composable utilities                      |

### Development Conventions

#### Component Standards

- Use Composition API to write components
- Adopt `<script setup>` syntax
- Component names use PascalCase
- Props and Emits use TypeScript interfaces

#### Style Standards

- Prioritize Tailwind CSS class names
- Custom styles in `<style scoped>`
- Follow responsive design principles
- Maintain green theme consistency

#### State Management

- Use Pinia to manage global state
- Divide stores by functional modules
- Use Composition API style
- Maintain state immutability

### Code Examples

#### Create New Page Component

```vue
<template>
  <div class="max-w-4xl mx-auto">
    <h1 class="text-2xl font-bold text-gray-900 mb-6">Page Title</h1>
    <!-- Page content -->
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";

// Component logic
const isLoading = ref(false);

onMounted(() => {
  // Initialization logic
});
</script>
```

#### Using Pinia Store

```typescript
// stores/example.ts
import { defineStore } from "pinia";
import { ref } from "vue";

export const useExampleStore = defineStore("example", () => {
  const data = ref([]);
  const isLoading = ref(false);

  const fetchData = async () => {
    isLoading.value = true;
    try {
      // API call
    } finally {
      isLoading.value = false;
    }
  };

  return {
    data,
    isLoading,
    fetchData,
  };
});
```

## 🌐 Deployment

### Build Commands

```bash
# Build for production
pnpm build

# Preview build results
pnpm preview
```

### Deployment Platforms

The project supports deployment to the following platforms:

- **Vercel** - Recommended, zero-config deployment
- **Netlify** - Static site deployment
- **GitHub Pages** - Free deployment option
- **Server** - Host with Nginx

### Environment Variables

```bash
# .env.production
VITE_API_BASE_URL=https://api.greendit.com
VITE_APP_TITLE=Greendit
```

## 📈 Roadmap

- [ ] Global search & content recommendations
- [ ] Multi-language support (i18n)
- [ ] PWA support
- [ ] Mobile app (Flutter/React Native)

## 🤝 Contributing

Contributions are welcome! Please follow these steps:

1. Fork the project
2. Create your feature branch: `git checkout -b feature/AmazingFeature`
3. Commit your changes: `git commit -m 'Add some AmazingFeature'`
4. Push to the branch: `git push origin feature/AmazingFeature`
5. Submit a Pull Request

### Commit Convention

Use [Conventional Commits](https://www.conventionalcommits.org/) specification:

- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation
- `style:` Formatting
- `refactor:` Refactoring
- `test:` Testing
- `chore:` Build process or auxiliary tool changes

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details

## 💬 Contact

- 🐛 Issues: [GitHub Issues](https://github.com/MEKXH/greendit/issues)
- 💬 Discussions: [GitHub Discussions](https://github.com/MEKXH/greendit/discussions)

## 🙏 Acknowledgments

Thanks to the following open source projects:

- [Vue.js](https://vuejs.org/) - The Progressive JavaScript Framework
- [Tailwind CSS](https://tailwindcss.com/) - A utility-first CSS framework
- [Reka UI](https://reka-ui.com/) - High-quality Vue component library (shadcn-vue style)
- [shadcn-vue](https://shadcn-vue.com/) - Vue port of shadcn/ui component library
- [Lucide](https://lucide.dev/) - Beautiful & simple icons
- [Vite](https://vitejs.dev/) - Next generation frontend tooling
- [Axios](https://axios-http.com/) - Promise based HTTP client
- [Marked](https://marked.js.org/) - Markdown parser
- [Highlight.js](https://highlightjs.org/) - Syntax highlighting for code
- [Pinia](https://pinia.vuejs.org/) - Intuitive state management for Vue.js

---

<div align="center">

**[⭐ Star this project](https://github.com/MEKXH/greendit)** • **[🐛 Report Issues](https://github.com/MEKXH/greendit/issues)** • **[💡 Feature Requests](https://github.com/MEKXH/greendit/issues)**

Made with ❤️ and Vue.js

</div>
