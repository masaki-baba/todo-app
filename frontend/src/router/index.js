import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

// ビューコンポーネントの遅延読み込み
const LoginView = () => import('@/views/LoginView.vue')
const TaskListView = () => import('@/views/TaskListView.vue')
const SettingsView = () => import('@/views/SettingsView.vue')

const routes = [
  {
    path: '/',
    redirect: '/tasks'
  },
  {
    path: '/login',
    name: 'Login',
    component: LoginView,
    meta: {
      requiresGuest: true,
      title: 'ログイン'
    }
  },
  {
    path: '/register',
    name: 'Register',
    component: LoginView,
    props: { mode: 'register' },
    meta: {
      requiresGuest: true,
      title: '新規登録'
    }
  },
  {
    path: '/tasks',
    name: 'TaskList',
    component: TaskListView,
    meta: {
      requiresAuth: true,
      title: 'タスク一覧'
    }
  },
  {
    path: '/settings',
    name: 'Settings',
    component: SettingsView,
    meta: {
      requiresAuth: true,
      title: '設定'
    }
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/tasks'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    } else {
      return { top: 0 }
    }
  }
})

// ナビゲーションガード
router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()
  
  // ページタイトルの設定
  if (to.meta.title) {
    document.title = `${to.meta.title} - TODO管理アプリ`
  } else {
    document.title = 'TODO管理アプリ'
  }
  
  // 認証が必要なページ
  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    next({ name: 'Login', query: { redirect: to.fullPath } })
    return
  }
  
  // ゲスト専用ページ（ログイン済みユーザーはアクセス不可）
  if (to.meta.requiresGuest && authStore.isAuthenticated) {
    next({ name: 'TaskList' })
    return
  }
  
  next()
})

export default router
