<template lang="pug">
aside.app-sidebar(:class="sidebarClasses")
  .app-sidebar__header
    h2.app-sidebar__title タスク管理
    BaseButton.app-sidebar__toggle(
      variant="ghost"
      circle
      @click="toggleSidebar"
    )
      | ☰
  
  .app-sidebar__content
    .app-sidebar__section
      .app-sidebar__section-title 統計
      .app-sidebar__stats
        .stats-card.stats-card--compact
          .stats-card__icon.stats-card__icon--primary
            | 📋
          .stats-card__value {{ totalTasks }}
          .stats-card__label 総タスク数
        
        .stats-card.stats-card--compact
          .stats-card__icon.stats-card__icon--warning
            | ⏰
          .stats-card__value {{ incompleteTasks }}
          .stats-card__label 未完了
        
        .stats-card.stats-card--compact
          .stats-card__icon.stats-card__icon--success
            | ✅
          .stats-card__value {{ completedTasks }}
          .stats-card__label 完了済み
    
    .app-sidebar__section
      .app-sidebar__section-title フィルター
      ul.filter-list
        li.filter-list__item
          router-link.filter-list__link(
            to="/tasks"
            :class="{ 'filter-list__link--active': currentFilter === 'all' }"
            @click="setFilter('all')"
          )
            .filter-list__icon 📋
            .filter-list__label すべて
            .filter-list__count {{ totalTasks }}
        
        li.filter-list__item
          a.filter-list__link(
            href="#"
            :class="{ 'filter-list__link--active': currentFilter === 'incomplete' }"
            @click.prevent="setFilter('incomplete')"
          )
            .filter-list__icon ⏳
            .filter-list__label 未完了
            .filter-list__count {{ incompleteTasks }}
        
        li.filter-list__item
          a.filter-list__link(
            href="#"
            :class="{ 'filter-list__link--active': currentFilter === 'completed' }"
            @click.prevent="setFilter('completed')"
          )
            .filter-list__icon ✅
            .filter-list__label 完了済み
            .filter-list__count {{ completedTasks }}
        
        li.filter-list__item
          a.filter-list__link(
            href="#"
            :class="{ 'filter-list__link--active': currentFilter === 'today' }"
            @click.prevent="setFilter('today')"
          )
            .filter-list__icon 📅
            .filter-list__label 今日期限
            .filter-list__count {{ todayTasks }}
        
        li.filter-list__item
          a.filter-list__link(
            href="#"
            :class="{ 'filter-list__link--active': currentFilter === 'overdue' }"
            @click.prevent="setFilter('overdue')"
          )
            .filter-list__icon 🚨
            .filter-list__label 期限切れ
            .filter-list__count {{ overdueTasks }}
    
    .app-sidebar__section
      .app-sidebar__section-title クイックアクション
      .app-sidebar__actions
        BaseButton.app-sidebar__action-btn(
          variant="primary"
          full
          @click="createTask"
        )
          | ➕ 新しいタスク
        
        BaseButton.app-sidebar__action-btn(
          variant="secondary"
          full
          @click="exportTasks"
        )
          | 📤 エクスポート
</template>

<script setup>
import { ref, computed } from 'vue'
import { useTaskStore } from '@/stores/task'
import BaseButton from '@/components/common/BaseButton.vue'

const taskStore = useTaskStore()

const collapsed = ref(false)
const currentFilter = ref('all')

const emit = defineEmits(['filter-change', 'create-task', 'export-tasks'])

const sidebarClasses = computed(() => {
  return [
    'app-sidebar',
    {
      'app-sidebar--collapsed': collapsed.value
    }
  ]
})

const totalTasks = computed(() => taskStore.tasks.length)
const incompleteTasks = computed(() => taskStore.incompleteCount)
const completedTasks = computed(() => taskStore.completedCount)
const todayTasks = computed(() => taskStore.todayTasks.length)
const overdueTasks = computed(() => taskStore.overdueTasks.length)

const toggleSidebar = () => {
  collapsed.value = !collapsed.value
}

const setFilter = (filter) => {
  currentFilter.value = filter
  emit('filter-change', filter)
}

const createTask = () => {
  emit('create-task')
}

const exportTasks = () => {
  emit('export-tasks')
}
</script>

<style lang="scss" scoped>
.app-sidebar {
  width: 300px;
  background-color: $white;
  border-right: 1px solid $gray-200;
  height: 100vh;
  position: sticky;
  top: 0;
  overflow-y: auto;
  @include custom-scrollbar;
  transition: all $transition-base;
  
  @include tablet {
    width: 250px;
  }
  
  @include mobile {
    position: fixed;
    left: 0;
    top: 0;
    z-index: $z-modal;
    transform: translateX(-100%);
    box-shadow: $shadow-xl;
    
    &:not(.app-sidebar--collapsed) {
      transform: translateX(0);
    }
  }
  
  &--collapsed {
    width: 60px;
    
    .app-sidebar__content {
      opacity: 0;
      pointer-events: none;
    }
    
    @include mobile {
      transform: translateX(-100%);
    }
  }
  
  &__header {
    padding: $spacing-6 $spacing-4 $spacing-4;
    border-bottom: 1px solid $gray-200;
    @include flex-between;
    align-items: center;
    
    @include mobile {
      padding: $spacing-4;
    }
  }
  
  &__title {
    font-size: $font-size-lg;
    font-weight: 700;
    color: $gray-900;
    margin: 0;
  }
  
  &__toggle {
    @include desktop {
      display: none;
    }
  }
  
  &__content {
    padding: $spacing-4;
    transition: all $transition-base;
  }
  
  &__section {
    margin-bottom: $spacing-8;
    
    &:last-child {
      margin-bottom: 0;
    }
  }
  
  &__section-title {
    font-size: $font-size-sm;
    font-weight: 600;
    color: $gray-700;
    margin: 0 0 $spacing-4;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }
  
  &__stats {
    display: grid;
    gap: $spacing-3;
  }
  
  &__actions {
    display: grid;
    gap: $spacing-3;
  }
  
  &__action-btn {
    justify-content: flex-start;
    gap: $spacing-2;
  }
}

.stats-card {
  &--compact {
    @include card;
    padding: $spacing-4;
    text-align: center;
    
    .stats-card__icon {
      width: 32px;
      height: 32px;
      margin: 0 auto $spacing-2;
      font-size: $font-size-lg;
    }
    
    .stats-card__value {
      font-size: $font-size-xl;
      font-weight: 700;
      color: $gray-900;
      margin: 0 0 $spacing-1;
    }
    
    .stats-card__label {
      font-size: $font-size-xs;
      color: $gray-600;
      margin: 0;
    }
  }
}

// モバイル用オーバーレイ
@include mobile {
  .app-sidebar:not(.app-sidebar--collapsed)::before {
    content: '';
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background-color: rgba($black, 0.5);
    z-index: -1;
  }
}
</style>
