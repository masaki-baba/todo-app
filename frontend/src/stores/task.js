import { defineStore } from 'pinia'
import api from '@/services/api'

export const useTaskStore = defineStore('task', {
  state: () => ({
    tasks: [],
    loading: false,
    error: null
  }),
  
  getters: {
    // 親タスクのみ取得
    rootTasks: (state) => {
      return state.tasks.filter(task => task.parent_id === null)
    },
    
    // 未完了タスク数
    incompleteCount: (state) => {
      return state.tasks.filter(task => task.is_completed === 0).length
    },
    
    // 完了タスク数
    completedCount: (state) => {
      return state.tasks.filter(task => task.is_completed === 1).length
    },
    
    // 今日期限のタスク
    todayTasks: (state) => {
      const today = new Date().toDateString()
      return state.tasks.filter(task => {
        if (!task.due_date) return false
        return new Date(task.due_date).toDateString() === today
      })
    },
    
    // 期限切れタスク
    overdueTasks: (state) => {
      const today = new Date()
      today.setHours(0, 0, 0, 0)
      return state.tasks.filter(task => {
        if (!task.due_date || task.is_completed === 1) return false
        return new Date(task.due_date) < today
      })
    }
  },
  
  actions: {
    async fetchTasks() {
      this.loading = true
      try {
        const response = await api.tasks.getAll()
        this.tasks = response.data.tasks || []
        this.error = null
      } catch (error) {
        this.error = error.response?.data?.error || 'タスクの取得に失敗しました'
      } finally {
        this.loading = false
      }
    },
    
    async createTask(taskData) {
      try {
        const response = await api.tasks.create(taskData)
        this.tasks.push(response.data.task)
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || 'タスクの作成に失敗しました'
        }
      }
    },
    
    async updateTask(taskId, updates) {
      try {
        const response = await api.tasks.update(taskId, updates)
        const index = this.tasks.findIndex(t => t.id === taskId)
        if (index !== -1) {
          this.tasks[index] = response.data.task
        }
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || 'タスクの更新に失敗しました'
        }
      }
    },
    
    async deleteTask(taskId) {
      try {
        const response = await api.tasks.delete(taskId)
        const deletedIds = response.data.deleted_task_ids
        this.tasks = this.tasks.filter(t => !deletedIds.includes(t.id))
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || 'タスクの削除に失敗しました'
        }
      }
    },
    
    async toggleTaskComplete(taskId) {
      try {
        const response = await api.tasks.toggle(taskId)
        const updatedTasks = response.data.updated_tasks
        
        // 更新されたタスクをStoreに反映
        updatedTasks.forEach(updatedTask => {
          const index = this.tasks.findIndex(t => t.id === updatedTask.id)
          if (index !== -1) {
            this.tasks[index].is_completed = updatedTask.is_completed
          }
        })
        
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || '完了状態の更新に失敗しました'
        }
      }
    }
  }
})
