<template lang="pug">
.task-list-page
  .task-list-layout
    AppSidebar(
      :is-open="sidebarOpen"
      @toggle="toggleSidebar"
      @filter-change="handleFilterChange"
      @create-task="handleCreateTask"
    )
    
    .task-list-main
      AppHeader(
        @toggle-sidebar="toggleSidebar"
        @search="handleSearch"
        @logout="handleLogout"
      )
      
      .task-list-content
        .task-list-header
          .task-list-title-section
            h1.task-list-title タスク一覧
            .task-count
              | {{ filteredTasksCount }}件のタスク
          
          .task-list-actions
            .view-toggle
              BaseButton(
                :variant="viewMode === 'list' ? 'primary' : 'ghost'"
                size="sm"
                @click="setViewMode('list')"
              )
                | 📋 リスト
              
              BaseButton(
                :variant="viewMode === 'grid' ? 'primary' : 'ghost'"
                size="sm"
                @click="setViewMode('grid')"
              )
                | 🔲 グリッド
            
            BaseButton(
              variant="primary"
              @click="handleCreateTask"
            )
              | ➕ 新しいタスク
        
        .task-list-filters
          .filter-row
            .search-section
              BaseInput(
                v-model="searchQuery"
                type="search"
                placeholder="タスクを検索..."
                clearable
                @input="handleSearch"
              )
                template(#prefix)
                  | 🔍
            
            .sort-section
              select.sort-select(v-model="sortBy" @change="handleSortChange")
                option(value="created_at") 作成日時
                option(value="due_date") 期限日
                option(value="priority") 優先度
                option(value="title") タイトル
              
              BaseButton(
                :variant="sortOrder === 'asc' ? 'primary' : 'ghost'"
                size="sm"
                @click="toggleSortOrder"
              )
                | {{ sortOrder === 'asc' ? '↑' : '↓' }}
        
        .task-list-container(v-if="!isLoading")
          .task-list-empty(v-if="filteredTasks.length === 0")
            .empty-icon 📝
            .empty-title タスクがありません
            .empty-description
              | {{ hasActiveFilters ? 'フィルター条件に一致するタスクがありません' : '新しいタスクを作成してみましょう' }}
            
            BaseButton(
              v-if="!hasActiveFilters"
              variant="primary"
              @click="handleCreateTask"
            )
              | ➕ 最初のタスクを作成
          
          .task-list-grid(
            v-else
            :class="{ 'task-list-grid--grid': viewMode === 'grid' }"
          )
            TaskItem(
              v-for="task in paginatedTasks"
              :key="task.id"
              :task="task"
              :view-mode="viewMode"
              @toggle="handleToggleTask"
              @edit="handleEditTask"
              @delete="handleDeleteTask"
              @create-subtask="handleCreateSubtask"
              @view-details="handleViewDetails"
            )
        
        LoadingSpinner(v-else overlay)
        
        .task-list-pagination(v-if="totalPages > 1")
          .pagination-info
            | {{ paginationStart }}-{{ paginationEnd }} / {{ filteredTasksCount }}件
          
          .pagination-controls
            BaseButton(
              variant="ghost"
              size="sm"
              :disabled="currentPage === 1"
              @click="goToPage(currentPage - 1)"
            )
              | ← 前へ
            
            .pagination-pages
              BaseButton(
                v-for="page in visiblePages"
                :key="page"
                :variant="page === currentPage ? 'primary' : 'ghost'"
                size="sm"
                @click="goToPage(page)"
              )
                | {{ page }}
            
            BaseButton(
              variant="ghost"
              size="sm"
              :disabled="currentPage === totalPages"
              @click="goToPage(currentPage + 1)"
            )
              | 次へ →

  TaskForm(
    v-model="showTaskForm"
    :task="editingTask"
    @save="handleSaveTask"
    @close="handleCloseTaskForm"
  )
  
  TaskDetailModal(
    v-model="showTaskDetail"
    :task="selectedTask"
    @toggle="handleToggleTask"
    @edit="handleEditTask"
    @delete="handleDeleteTask"
    @create-subtask="handleCreateSubtask"
    @close="handleCloseTaskDetail"
  )
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTaskStore } from '@/stores/task'
import { useAuthStore } from '@/stores/auth'
import { showSuccessMessage, showErrorMessage, debounce } from '@/utils/helpers'

import AppHeader from '@/components/layout/AppHeader.vue'
import AppSidebar from '@/components/layout/AppSidebar.vue'
import TaskItem from '@/components/task/TaskItem.vue'
import TaskForm from '@/components/task/TaskForm.vue'
import TaskDetailModal from '@/components/task/TaskDetailModal.vue'
import BaseInput from '@/components/common/BaseInput.vue'
import BaseButton from '@/components/common/BaseButton.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const router = useRouter()
const taskStore = useTaskStore()
const authStore = useAuthStore()

// UI状態
const sidebarOpen = ref(false)
const viewMode = ref('list') // 'list' | 'grid'
const showTaskForm = ref(false)
const showTaskDetail = ref(false)
const editingTask = ref(null)
const selectedTask = ref(null)

// フィルタリング・ソート・検索
const searchQuery = ref('')
const sortBy = ref('created_at')
const sortOrder = ref('desc')
const activeFilters = ref({
  status: 'all', // 'all' | 'pending' | 'completed'
  priority: 'all', // 'all' | 'high' | 'medium' | 'low'
  dueDate: 'all' // 'all' | 'today' | 'week' | 'overdue'
})

// ページネーション
const currentPage = ref(1)
const itemsPerPage = ref(20)

// 計算プロパティ
const isLoading = computed(() => taskStore.loading)

const filteredTasks = computed(() => {
  let tasks = [...taskStore.tasks]
  
  // 検索フィルタ
  if (searchQuery.value.trim()) {
    const query = searchQuery.value.toLowerCase()
    tasks = tasks.filter(task => 
      task.title.toLowerCase().includes(query) ||
      (task.description && task.description.toLowerCase().includes(query))
    )
  }
  
  // ステータスフィルタ
  if (activeFilters.value.status !== 'all') {
    tasks = tasks.filter(task => {
      if (activeFilters.value.status === 'completed') {
        return task.is_completed === 1
      } else {
        return task.is_completed === 0
      }
    })
  }
  
  // 優先度フィルタ
  if (activeFilters.value.priority !== 'all') {
    tasks = tasks.filter(task => task.priority === activeFilters.value.priority)
  }
  
  // 期限日フィルタ
  if (activeFilters.value.dueDate !== 'all') {
    const now = new Date()
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
    const weekFromNow = new Date(today.getTime() + 7 * 24 * 60 * 60 * 1000)
    
    tasks = tasks.filter(task => {
      if (!task.due_date) return false
      const dueDate = new Date(task.due_date)
      
      switch (activeFilters.value.dueDate) {
        case 'today':
          return dueDate.toDateString() === today.toDateString()
        case 'week':
          return dueDate >= today && dueDate <= weekFromNow
        case 'overdue':
          return dueDate < today && task.is_completed === 0
        default:
          return true
      }
    })
  }
  
  // ソート
  tasks.sort((a, b) => {
    let aValue = a[sortBy.value]
    let bValue = b[sortBy.value]
    
    // 日付の場合
    if (sortBy.value.includes('date')) {
      aValue = aValue ? new Date(aValue) : new Date(0)
      bValue = bValue ? new Date(bValue) : new Date(0)
    }
    
    // 文字列の場合
    if (typeof aValue === 'string') {
      aValue = aValue.toLowerCase()
      bValue = bValue.toLowerCase()
    }
    
    let result = 0
    if (aValue < bValue) result = -1
    else if (aValue > bValue) result = 1
    
    return sortOrder.value === 'asc' ? result : -result
  })
  
  return tasks
})

const filteredTasksCount = computed(() => filteredTasks.value.length)

const totalPages = computed(() => 
  Math.ceil(filteredTasksCount.value / itemsPerPage.value)
)

const paginatedTasks = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage.value
  const end = start + itemsPerPage.value
  return filteredTasks.value.slice(start, end)
})

const paginationStart = computed(() => 
  filteredTasksCount.value === 0 ? 0 : (currentPage.value - 1) * itemsPerPage.value + 1
)

const paginationEnd = computed(() => 
  Math.min(currentPage.value * itemsPerPage.value, filteredTasksCount.value)
)

const visiblePages = computed(() => {
  const pages = []
  const maxVisible = 5
  let start = Math.max(1, currentPage.value - Math.floor(maxVisible / 2))
  let end = Math.min(totalPages.value, start + maxVisible - 1)
  
  if (end - start + 1 < maxVisible) {
    start = Math.max(1, end - maxVisible + 1)
  }
  
  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  
  return pages
})

const hasActiveFilters = computed(() => {
  return searchQuery.value.trim() !== '' ||
         activeFilters.value.status !== 'all' ||
         activeFilters.value.priority !== 'all' ||
         activeFilters.value.dueDate !== 'all'
})

// メソッド
const toggleSidebar = () => {
  sidebarOpen.value = !sidebarOpen.value
}

const setViewMode = (mode) => {
  viewMode.value = mode
  localStorage.setItem('taskListViewMode', mode)
}

const handleSearch = debounce((query) => {
  searchQuery.value = query
  currentPage.value = 1
}, 300)

const handleFilterChange = (filters) => {
  activeFilters.value = { ...filters }
  currentPage.value = 1
}

const handleSortChange = () => {
  currentPage.value = 1
}

const toggleSortOrder = () => {
  sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  currentPage.value = 1
}

const goToPage = (page) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

// タスク操作
const handleCreateTask = () => {
  editingTask.value = null
  showTaskForm.value = true
}

const handleEditTask = (task) => {
  editingTask.value = task
  showTaskForm.value = true
}

const handleSaveTask = async (taskData) => {
  try {
    if (editingTask.value) {
      await taskStore.updateTask(editingTask.value.id, taskData)
      showSuccessMessage('タスクを更新しました')
    } else {
      await taskStore.createTask(taskData)
      showSuccessMessage('タスクを作成しました')
    }
    handleCloseTaskForm()
  } catch (error) {
    console.error('Task save error:', error)
    showErrorMessage('タスクの保存に失敗しました')
  }
}

const handleCloseTaskForm = () => {
  showTaskForm.value = false
  editingTask.value = null
}

const handleToggleTask = async (taskId) => {
  try {
    await taskStore.toggleTask(taskId)
    showSuccessMessage('タスクの状態を更新しました')
  } catch (error) {
    console.error('Task toggle error:', error)
    showErrorMessage('タスクの更新に失敗しました')
  }
}

const handleDeleteTask = async (taskId) => {
  try {
    await taskStore.deleteTask(taskId)
    showSuccessMessage('タスクを削除しました')
  } catch (error) {
    console.error('Task delete error:', error)
    showErrorMessage('タスクの削除に失敗しました')
  }
}

const handleCreateSubtask = (parentTask) => {
  editingTask.value = {
    parent_id: parentTask.id,
    title: '',
    description: '',
    priority: 'medium',
    due_date: null
  }
  showTaskForm.value = true
}

const handleViewDetails = (task) => {
  selectedTask.value = task
  showTaskDetail.value = true
}

const handleCloseTaskDetail = () => {
  showTaskDetail.value = false
  selectedTask.value = null
}

const handleLogout = async () => {
  try {
    await authStore.logout()
    showSuccessMessage('ログアウトしました')
    router.push('/login?message=logout')
  } catch (error) {
    console.error('Logout error:', error)
    showErrorMessage('ログアウトに失敗しました')
  }
}

// ライフサイクル
onMounted(async () => {
  // 保存されたビューモードを復元
  const savedViewMode = localStorage.getItem('taskListViewMode')
  if (savedViewMode) {
    viewMode.value = savedViewMode
  }
  
  // タスクを読み込み
  try {
    await taskStore.fetchTasks()
  } catch (error) {
    console.error('Failed to fetch tasks:', error)
    showErrorMessage('タスクの読み込みに失敗しました')
  }
})

// フィルタが変更されたときにページをリセット
watch([searchQuery, activeFilters], () => {
  currentPage.value = 1
}, { deep: true })
</script>

<style lang="scss" scoped>
.task-list-page {
  min-height: 100vh;
  background-color: $gray-50;
}

.task-list-layout {
  @include flex-start;
  min-height: 100vh;
}

.task-list-main {
  flex: 1;
  min-width: 0;
}

.task-list-content {
  padding: $spacing-6;
  
  @include mobile {
    padding: $spacing-4;
  }
}

.task-list-header {
  @include flex-between;
  align-items: flex-start;
  margin-bottom: $spacing-6;
  
  @include mobile {
    flex-direction: column;
    gap: $spacing-4;
  }
}

.task-list-title-section {
  .task-list-title {
    font-size: $font-size-2xl;
    font-weight: 700;
    color: $gray-900;
    margin: 0 0 $spacing-1;
  }
  
  .task-count {
    font-size: $font-size-sm;
    color: $gray-600;
  }
}

.task-list-actions {
  @include flex-start;
  gap: $spacing-4;
  
  @include mobile {
    width: 100%;
    justify-content: space-between;
  }
}

.view-toggle {
  @include flex-start;
  gap: $spacing-1;
  border: 1px solid $gray-200;
  border-radius: $border-radius-md;
  padding: 2px;
}

.task-list-filters {
  margin-bottom: $spacing-6;
}

.filter-row {
  @include flex-start;
  gap: $spacing-4;
  align-items: flex-end;
  
  @include mobile {
    flex-direction: column;
    align-items: stretch;
  }
}

.search-section {
  flex: 1;
  max-width: 400px;
  
  @include mobile {
    max-width: none;
  }
}

.sort-section {
  @include flex-start;
  gap: $spacing-2;
  align-items: center;
}

.sort-select {
  padding: $spacing-2 $spacing-3;
  border: 1px solid $gray-300;
  border-radius: $border-radius-md;
  font-size: $font-size-sm;
  background: white;
  
  &:focus {
    outline: none;
    border-color: $primary-500;
    box-shadow: 0 0 0 3px rgba($primary-500, 0.1);
  }
}

.task-list-container {
  position: relative;
}

.task-list-empty {
  text-align: center;
  padding: $spacing-12 $spacing-6;
  
  .empty-icon {
    font-size: 4rem;
    margin-bottom: $spacing-4;
  }
  
  .empty-title {
    font-size: $font-size-xl;
    font-weight: 600;
    color: $gray-900;
    margin: 0 0 $spacing-2;
  }
  
  .empty-description {
    font-size: $font-size-base;
    color: $gray-600;
    margin: 0 0 $spacing-6;
  }
}

.task-list-grid {
  display: grid;
  gap: $spacing-4;
  
  &--grid {
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    
    @include mobile {
      grid-template-columns: 1fr;
    }
  }
}

.task-list-pagination {
  @include flex-between;
  align-items: center;
  margin-top: $spacing-8;
  padding-top: $spacing-6;
  border-top: 1px solid $gray-200;
  
  @include mobile {
    flex-direction: column;
    gap: $spacing-4;
  }
}

.pagination-info {
  font-size: $font-size-sm;
  color: $gray-600;
}

.pagination-controls {
  @include flex-start;
  align-items: center;
  gap: $spacing-2;
}

.pagination-pages {
  @include flex-start;
  gap: $spacing-1;
}
</style>
