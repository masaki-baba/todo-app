<template lang="pug">
.task-list
  .task-list__header
    h2.task-list__title {{ title }}
    .task-list__actions
      BaseInput.task-list__search(
        v-model="searchQuery"
        placeholder="タスクを検索..."
        clearable
        @input="handleSearch"
      )
        template(#icon)
          | 🔍
      
      .task-list__view-toggle
        BaseButton.task-list__view-btn(
          :class="{ 'task-list__view-btn--active': viewMode === 'list' }"
          @click="setViewMode('list')"
        )
          | 📋
        BaseButton.task-list__view-btn(
          :class="{ 'task-list__view-btn--active': viewMode === 'grid' }"
          @click="setViewMode('grid')"
        )
          | ⊞
  
  .sort-filter-bar
    .sort-filter-bar__left
      .sort-filter-bar__count
        strong {{ filteredTasks.length }}
        | 件のタスク
      .sort-filter-bar__sort
        | 並び順:
        select.select(v-model="sortBy" @change="handleSort")
          option(value="created_at") 作成日時
          option(value="due_date") 期限日
          option(value="title") タスク名
          option(value="priority") 優先度
    
    .sort-filter-bar__right
      BaseButton(
        variant="ghost"
        size="sm"
        @click="toggleSortOrder"
      )
        | {{ sortOrder === 'asc' ? '↑' : '↓' }}
  
  .task-list__content(:class="contentClasses")
    LoadingSpinner(v-if="loading" text="タスクを読み込み中...")
    
    .task-list__empty(v-else-if="filteredTasks.length === 0")
      .task-list__empty__icon 📝
      .task-list__empty__title タスクがありません
      .task-list__empty__message 
        | {{ searchQuery ? '検索条件に一致するタスクが見つかりません' : '新しいタスクを作成してみましょう' }}
      BaseButton(
        v-if="!searchQuery"
        variant="primary"
        @click="createTask"
      )
        | ➕ 最初のタスクを作成
    
    .task-list__error(v-else-if="error")
      .task-list__error__icon ⚠️
      .task-list__error__title エラーが発生しました
      .task-list__error__message {{ error }}
      BaseButton(
        variant="secondary"
        @click="retryLoad"
      )
        | 🔄 再試行
    
    .task-list__items(v-else)
      TaskItem(
        v-for="task in filteredTasks"
        :key="task.id"
        :task="task"
        :view-mode="viewMode"
        @toggle="handleToggle"
        @edit="handleEdit"
        @delete="handleDelete"
        @create-subtask="handleCreateSubtask"
      )
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useTaskStore } from '@/stores/task'
import { debounce } from '@/utils/helpers'
import BaseButton from '@/components/common/BaseButton.vue'
import BaseInput from '@/components/common/BaseInput.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import TaskItem from './TaskItem.vue'

const taskStore = useTaskStore()

const searchQuery = ref('')
const viewMode = ref('list')
const sortBy = ref('created_at')
const sortOrder = ref('desc')

const props = defineProps({
  title: {
    type: String,
    default: 'タスク一覧'
  },
  filter: {
    type: String,
    default: 'all'
  }
})

const emit = defineEmits(['create-task', 'edit-task', 'create-subtask'])

const loading = computed(() => taskStore.loading)
const error = computed(() => taskStore.error)

const filteredTasks = computed(() => {
  let tasks = [...taskStore.tasks]
  
  // フィルター適用
  switch (props.filter) {
    case 'incomplete':
      tasks = tasks.filter(task => task.is_completed === 0)
      break
    case 'completed':
      tasks = tasks.filter(task => task.is_completed === 1)
      break
    case 'today':
      tasks = taskStore.todayTasks
      break
    case 'overdue':
      tasks = taskStore.overdueTasks
      break
    default:
      // 'all' - すべてのタスク
      break
  }
  
  // 検索フィルター
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    tasks = tasks.filter(task => 
      task.title.toLowerCase().includes(query) ||
      (task.description && task.description.toLowerCase().includes(query))
    )
  }
  
  // ソート
  tasks.sort((a, b) => {
    let aValue, bValue
    
    switch (sortBy.value) {
      case 'due_date':
        aValue = a.due_date ? new Date(a.due_date) : new Date('9999-12-31')
        bValue = b.due_date ? new Date(b.due_date) : new Date('9999-12-31')
        break
      case 'title':
        aValue = a.title.toLowerCase()
        bValue = b.title.toLowerCase()
        break
      case 'priority':
        const priorityOrder = { high: 3, medium: 2, low: 1 }
        aValue = priorityOrder[a.priority] || 0
        bValue = priorityOrder[b.priority] || 0
        break
      default: // created_at
        aValue = new Date(a.created_at)
        bValue = new Date(b.created_at)
        break
    }
    
    if (sortOrder.value === 'asc') {
      return aValue > bValue ? 1 : -1
    } else {
      return aValue < bValue ? 1 : -1
    }
  })
  
  return tasks
})

const contentClasses = computed(() => {
  return [
    'task-list__content',
    {
      [`task-list__content--${viewMode.value}`]: true
    }
  ]
})

const handleSearch = debounce((query) => {
  // 検索処理は computed で自動実行される
}, 300)

const setViewMode = (mode) => {
  viewMode.value = mode
  localStorage.setItem('task-view-mode', mode)
}

const handleSort = () => {
  // ソート処理は computed で自動実行される
}

const toggleSortOrder = () => {
  sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
}

const handleToggle = async (taskId) => {
  await taskStore.toggleTaskComplete(taskId)
}

const handleEdit = (task) => {
  emit('edit-task', task)
}

const handleDelete = async (taskId) => {
  if (confirm('このタスクを削除してもよろしいですか？')) {
    await taskStore.deleteTask(taskId)
  }
}

const handleCreateSubtask = (parentTask) => {
  emit('create-subtask', parentTask)
}

const createTask = () => {
  emit('create-task')
}

const retryLoad = () => {
  taskStore.fetchTasks()
}

// ビューモードを復元
const savedViewMode = localStorage.getItem('task-view-mode')
if (savedViewMode) {
  viewMode.value = savedViewMode
}
</script>

<style lang="scss" scoped>
.task-list {
  &__content {
    &--grid {
      .task-list__items {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
        gap: $spacing-4;
        
        @include mobile {
          grid-template-columns: 1fr;
        }
      }
    }
    
    &--list {
      .task-list__items {
        display: flex;
        flex-direction: column;
        gap: $spacing-3;
      }
    }
  }
}
</style>
