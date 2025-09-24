<template lang="pug">
header.app-header
  .app-header__container
    .app-header__left
      router-link.app-header__logo(to="/tasks")
        .app-header__logo-icon 📝
        .app-header__logo-text TODO
    
    .app-header__center
      .app-header__search(v-if="showSearch")
        BaseInput(
          v-model="searchQuery"
          placeholder="タスクを検索..."
          clearable
          @input="handleSearch"
        )
          template(#icon)
            | 🔍
    
    .app-header__right
      .app-header__actions
        BaseButton(
          variant="ghost"
          circle
          @click="toggleNotifications"
          :class="{ 'app-header__notification--active': hasNotifications }"
        )
          | 🔔
        
        .app-header__user-menu
          BaseButton(
            variant="ghost"
            @click="toggleUserMenu"
            ref="userMenuButton"
          )
            .app-header__avatar {{ userInitials }}
            | {{ user?.name }}
            .app-header__chevron(:class="{ 'app-header__chevron--open': showUserMenu }")
              | ▼
          
          transition(name="dropdown")
            .app-header__dropdown(v-if="showUserMenu" @click.stop)
              .app-header__dropdown-item(@click="goToSettings")
                | ⚙️ 設定
              .app-header__dropdown-divider
              .app-header__dropdown-item.app-header__dropdown-item--danger(@click="handleLogout")
                | 🚪 ログアウト

  .app-header__notifications(v-if="showNotifications")
    .app-header__notifications-header
      h3 通知
      BaseButton(variant="ghost" size="sm" @click="markAllAsRead") すべて既読
    .app-header__notifications-list
      .app-header__notification-item(
        v-for="notification in notifications"
        :key="notification.id"
        :class="{ 'app-header__notification-item--unread': !notification.read }"
      )
        .app-header__notification-content
          .app-header__notification-title {{ notification.title }}
          .app-header__notification-message {{ notification.message }}
          .app-header__notification-time {{ formatTime(notification.created_at) }}
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { debounce } from '@/utils/helpers'
import BaseButton from '@/components/common/BaseButton.vue'
import BaseInput from '@/components/common/BaseInput.vue'

const router = useRouter()
const authStore = useAuthStore()

const searchQuery = ref('')
const showUserMenu = ref(false)
const showNotifications = ref(false)
const userMenuButton = ref(null)

const props = defineProps({
  showSearch: {
    type: Boolean,
    default: true
  }
})

const emit = defineEmits(['search'])

// 通知データ（実際の実装ではAPIから取得）
const notifications = ref([
  {
    id: 1,
    title: 'タスクの期限が近づいています',
    message: '「プロジェクト設計書作成」の期限は明日です',
    created_at: new Date(Date.now() - 1000 * 60 * 30), // 30分前
    read: false
  },
  {
    id: 2,
    title: 'タスクが完了されました',
    message: '「環境構築」が完了しました',
    created_at: new Date(Date.now() - 1000 * 60 * 60 * 2), // 2時間前
    read: true
  }
])

const user = computed(() => authStore.user)

const userInitials = computed(() => {
  if (!user.value?.name) return '?'
  return user.value.name
    .split(' ')
    .map(word => word.charAt(0))
    .join('')
    .toUpperCase()
    .slice(0, 2)
})

const hasNotifications = computed(() => {
  return notifications.value.some(n => !n.read)
})

const handleSearch = debounce((query) => {
  emit('search', query)
}, 300)

const toggleUserMenu = () => {
  showUserMenu.value = !showUserMenu.value
  if (showNotifications.value) {
    showNotifications.value = false
  }
}

const toggleNotifications = () => {
  showNotifications.value = !showNotifications.value
  if (showUserMenu.value) {
    showUserMenu.value = false
  }
}

const goToSettings = () => {
  router.push('/settings')
  showUserMenu.value = false
}

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
  showUserMenu.value = false
}

const markAllAsRead = () => {
  notifications.value.forEach(n => n.read = true)
}

const formatTime = (date) => {
  const now = new Date()
  const diff = now - date
  const minutes = Math.floor(diff / (1000 * 60))
  const hours = Math.floor(diff / (1000 * 60 * 60))
  const days = Math.floor(diff / (1000 * 60 * 60 * 24))
  
  if (minutes < 60) {
    return `${minutes}分前`
  } else if (hours < 24) {
    return `${hours}時間前`
  } else {
    return `${days}日前`
  }
}

const handleClickOutside = (event) => {
  if (showUserMenu.value && !userMenuButton.value?.$el.contains(event.target)) {
    showUserMenu.value = false
  }
  if (showNotifications.value && !event.target.closest('.app-header__notifications')) {
    showNotifications.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style lang="scss" scoped>
.app-header {
  background-color: $white;
  border-bottom: 1px solid $gray-200;
  position: sticky;
  top: 0;
  z-index: $z-sticky;
  box-shadow: $shadow-sm;
  
  &__container {
    @extend .container;
    @include flex-between;
    align-items: center;
    padding-top: $spacing-4;
    padding-bottom: $spacing-4;
  }
  
  &__left {
    @include flex-start;
    align-items: center;
  }
  
  &__logo {
    @include flex-start;
    align-items: center;
    gap: $spacing-2;
    text-decoration: none;
    color: $gray-900;
    font-weight: 700;
    font-size: $font-size-lg;
    
    &:hover {
      color: $primary-color;
    }
  }
  
  &__logo-icon {
    font-size: $font-size-2xl;
  }
  
  &__center {
    flex: 1;
    max-width: 400px;
    margin: 0 $spacing-8;
    
    @include mobile {
      display: none;
    }
  }
  
  &__search {
    width: 100%;
  }
  
  &__right {
    @include flex-start;
    align-items: center;
  }
  
  &__actions {
    @include flex-start;
    align-items: center;
    gap: $spacing-2;
  }
  
  &__notification {
    position: relative;
    
    &--active::after {
      content: '';
      position: absolute;
      top: 8px;
      right: 8px;
      width: 8px;
      height: 8px;
      background-color: $error-color;
      border-radius: $border-radius-full;
      border: 2px solid $white;
    }
  }
  
  &__user-menu {
    position: relative;
  }
  
  &__avatar {
    width: 32px;
    height: 32px;
    border-radius: $border-radius-full;
    background: linear-gradient(135deg, $primary-color 0%, $primary-dark 100%);
    color: $white;
    @include flex-center;
    font-size: $font-size-sm;
    font-weight: 600;
    margin-right: $spacing-2;
  }
  
  &__chevron {
    margin-left: $spacing-1;
    font-size: $font-size-xs;
    transition: transform $transition-base;
    
    &--open {
      transform: rotate(180deg);
    }
  }
  
  &__dropdown {
    position: absolute;
    top: 100%;
    right: 0;
    margin-top: $spacing-2;
    background-color: $white;
    border: 1px solid $gray-200;
    border-radius: $border-radius-lg;
    box-shadow: $shadow-lg;
    min-width: 200px;
    overflow: hidden;
    z-index: $z-dropdown;
  }
  
  &__dropdown-item {
    padding: $spacing-3 $spacing-4;
    cursor: pointer;
    @include flex-start;
    align-items: center;
    gap: $spacing-2;
    font-size: $font-size-sm;
    color: $gray-700;
    transition: background-color $transition-fast;
    
    &:hover {
      background-color: $gray-50;
    }
    
    &--danger {
      color: $error-color;
      
      &:hover {
        background-color: rgba($error-color, 0.05);
      }
    }
  }
  
  &__dropdown-divider {
    height: 1px;
    background-color: $gray-200;
    margin: $spacing-1 0;
  }
  
  &__notifications {
    position: absolute;
    top: 100%;
    right: $spacing-4;
    margin-top: $spacing-2;
    background-color: $white;
    border: 1px solid $gray-200;
    border-radius: $border-radius-lg;
    box-shadow: $shadow-lg;
    width: 350px;
    max-height: 400px;
    overflow: hidden;
    z-index: $z-dropdown;
    
    @include mobile {
      width: calc(100vw - #{$spacing-8});
      right: $spacing-4;
    }
  }
  
  &__notifications-header {
    padding: $spacing-4;
    border-bottom: 1px solid $gray-200;
    @include flex-between;
    align-items: center;
    
    h3 {
      margin: 0;
      font-size: $font-size-base;
      font-weight: 600;
      color: $gray-900;
    }
  }
  
  &__notifications-list {
    max-height: 300px;
    overflow-y: auto;
    @include custom-scrollbar;
  }
  
  &__notification-item {
    padding: $spacing-4;
    border-bottom: 1px solid $gray-100;
    cursor: pointer;
    transition: background-color $transition-fast;
    
    &:hover {
      background-color: $gray-50;
    }
    
    &:last-child {
      border-bottom: none;
    }
    
    &--unread {
      background-color: rgba($primary-color, 0.02);
      border-left: 3px solid $primary-color;
    }
  }
  
  &__notification-content {
    
  }
  
  &__notification-title {
    font-size: $font-size-sm;
    font-weight: 600;
    color: $gray-900;
    margin: 0 0 $spacing-1;
  }
  
  &__notification-message {
    font-size: $font-size-sm;
    color: $gray-600;
    margin: 0 0 $spacing-2;
  }
  
  &__notification-time {
    font-size: $font-size-xs;
    color: $gray-500;
  }
}

// ドロップダウンアニメーション
.dropdown-enter-active,
.dropdown-leave-active {
  transition: all $transition-fast ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}
</style>
