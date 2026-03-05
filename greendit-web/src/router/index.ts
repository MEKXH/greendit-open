import { createRouter, createWebHistory } from 'vue-router'
import DefaultLayout from '@/views/layout/DefaultLayout.vue'
import { useAuthStore } from '@/stores/auth'
import { routerLogger } from '@/utils/logger'
import { showError } from '@/composables/useToast'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      component: DefaultLayout,
      children: [
        {
          path: '',
          name: 'home',
          component: () => import('@/views/Home.vue'),
          meta: { title: '首页' }
        },
        {
          path: '/hot',
          name: 'hot',
          component: () => import('@/views/Hot.vue'),
          meta: { title: '热门' }
        },
        {
          path: '/new',
          name: 'new',
          component: () => import('@/views/New.vue'),
          meta: { title: '最新' }
        },
        {
          path: '/g/:community',
          name: 'community',
          component: () => import('@/views/Community.vue'),
          props: true,
          meta: { title: '社区' }
        },
        {
          path: '/g/:community/settings',
          name: 'community-settings',
          component: () => import('@/views/CommunitySettings.vue'),
          props: true,
          meta: { title: '社区设置', requiresAuth: true }
        },
        {
          path: '/g/:community/submit',
          name: 'submit',
          component: () => import('@/views/CreatePost.vue'),
          props: true,
          meta: { title: '发布帖子', requiresAuth: true }
        },
        {
          path: '/create-post',
          name: 'create-post',
          component: () => import('@/views/CreatePost.vue'),
          meta: { title: '创建帖子', requiresAuth: true }
        },
        {
          path: '/post/:id',
          name: 'post',
          component: () => import('@/views/Post.vue'),
          props: true,
          meta: { title: '帖子详情' }
        },
        {
          path: '/user/:username',
          name: 'user',
          component: () => import('@/views/User.vue'),
          props: true,
          meta: { title: '用户主页' }
        },
        {
          path: '/communities',
          name: 'communities',
          component: () => import('@/views/Communities.vue'),
          meta: { title: '浏览社区' }
        },
        {
          path: '/create-community',
          name: 'create-community',
          component: () => import('@/views/CreateCommunity.vue'),
          meta: { title: '创建社区', requiresAuth: true }
        },
        {
          path: '/search',
          name: 'search',
          component: () => import('@/views/Search.vue'),
          meta: { title: '搜索结果' }
        },
        {
          path: '/saved',
          name: 'saved',
          component: () => import('@/views/Saved.vue'),
          meta: { title: '我的收藏', requiresAuth: true }
        },
        {
          path: '/settings',
          name: 'settings',
          component: () => import('@/views/Settings.vue'),
          meta: { title: '设置', requiresAuth: true }
        },
        {
          path: '/messages',
          name: 'messages',
          component: () => import('@/views/Messages.vue'),
          meta: { title: '消息', requiresAuth: true }
        },
        {
          path: '/notifications',
          name: 'notifications',
          component: () => import('@/views/Notifications.vue'),
          meta: { title: '通知', requiresAuth: true }
        },
        {
          path: '/terms',
          name: 'terms',
          component: () => import('@/views/Terms.vue'),
          meta: { title: '服务条款' }
        },
        {
          path: '/community-guidelines',
          name: 'community-guidelines',
          component: () => import('@/views/CommunityGuidelines.vue'),
          meta: { title: '社区准则' }
        },
        {
          path: '/help',
          name: 'help',
          component: () => import('@/views/Help.vue'),
          meta: { title: '帮助中心' }
        },
        {
          path: '/privacy-policy',
          name: 'privacy-policy',
          component: () => import('@/views/PrivacyPolicy.vue'),
          meta: { title: '隐私政策' }
        },
        {
          path: '/contact-us',
          name: 'contact-us',
          component: () => import('@/views/ContactUs.vue'),
          meta: { title: '联系我们' }
        },
        {
          path: '/feedback',
          name: 'feedback',
          component: () => import('@/views/FeedBack.vue'),
          meta: { title: '意见反馈' }
        },
        {
          path: '/tags',
          name: 'tags',
          component: () => import('@/views/Tags.vue'),
          meta: { title: '热门标签' }
        },
        {
          path: '/tags/:id',
          name: 'tag-detail',
          component: () => import('@/views/TagDetail.vue'),
          props: true,
          meta: { title: '标签详情' }
        }
      ]
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/auth/Login.vue'),
      meta: {
        title: '登录',
        guestOnly: true,
        layout: 'auth'
      }
    },
    {
      path: '/register',
      name: 'register',
      component: () => import('@/views/auth/Register.vue'),
      meta: {
        title: '注册',
        guestOnly: true,
        layout: 'auth'
      }
    },
    {
      path: '/forgot-password',
      name: 'forgot-password',
      component: () => import('@/views/auth/ForgotPassword.vue'),
      meta: {
        title: '忘记密码',
        guestOnly: true,
        layout: 'auth'
      }
    },
    {
      path: '/admin',
      component: () => import('@/layouts/AdminLayout.vue'),
      meta: { requiresAuth: true, requiresAdmin: true },
      children: [
        {
          path: '',
          name: 'admin-dashboard',
          component: () => import('@/views/admin/Dashboard.vue'),
          meta: { title: '管理后台' }
        },
        {
          path: 'communities',
          name: 'admin-communities',
          component: () => import('@/views/admin/Communities.vue'),
          meta: { title: '社区管理' }
        },
        {
          path: 'broadcast',
          name: 'admin-broadcast',
          component: () => import('@/views/admin/Broadcast.vue'),
          meta: { title: '系统广播' }
        },
        {
          path: 'bot-stats',
          name: 'admin-bot-stats',
          component: () => import('@/views/admin/BotStats.vue'),
          meta: { title: '机器人统计' }
        }
      ]
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('@/views/NotFound.vue'),
      meta: { title: '页面未找到' }
    }
  ],
  scrollBehavior(to, _from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    }
    if (to.hash) {
      return { el: to.hash, behavior: 'smooth' }
    }
    return { top: 0 }
  }
})

router.beforeEach((to, _from, next) => {
  try {
    const authStore = useAuthStore()

    if (to.meta.title) {
      document.title = `${to.meta.title} - Greendit`
    }

    if (to.meta.requiresAuth && !authStore.isAuthenticated) {
      next({ name: 'login', query: { redirect: to.fullPath } })
      return
    }

    if (to.meta.requiresAdmin && !authStore.isAdmin) {
      next({ name: 'home' })
      return
    }

    if (to.meta.guestOnly && authStore.isAuthenticated) {
      next({ name: 'home' })
      return
    }

    next()
  } catch (error) {
    routerLogger.error('Navigation error', undefined, error)
    try {
      showError('页面跳转时发生错误，请刷新页面重试')
    } catch {
      // toast 不可用时静默处理
    }
    next(false) // Cancel navigation on error
  }
})

export default router