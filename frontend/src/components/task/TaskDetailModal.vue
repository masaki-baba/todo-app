<template lang="pug">
BaseModal(
  v-model="isVisible"
  :title="task?.title || 'タスク詳細'"
  size="lg"
  @close="handleClose"
)
  .task-detail(v-if="task")
    .task-detail__header
      .task-detail__status
        .checkbox
          input(
            type="checkbox"
            :checked="task.is_completed === 1"
            @change="handleToggle"
          )
          .checkbox__mark
        .task-detail__completion-text
          | {{ task.is_completed === 1 ? '完了済み' : '未完了' }}
      
      .task-detail__actions
        BaseButton(
          variant="secondary"
          size="sm"
          @click="handleEdit"
        )
          | ✏️ 編集
        
        BaseButton(
          variant="danger"
          size="sm"
          @click="handleDelete"
        )
          | 🗑️ 削除
    
    .task-detail__content
      .task-detail__section(v-if="task.description")
        h3.task-detail__section-title 説明
        p.task-detail__description {{ task.description }}
      
      .task-detail__meta
        .task-detail__meta-item(v-if="task.due_date")
          .task-detail__meta-label 期限日
          .task-detail__meta-value(:class="dueDateClasses")
            | 📅 {{ formatDueDate(task.due_date) }}
        
        .task-detail__meta-item(v-if="task.priority")
          .task-detail__meta-label 優先度
          .task-detail__meta-value
            .task-detail__priority(:class="`task-detail__priority--${task.priority}`")
              | {{ priorityLabel }}
        
        .task-detail__meta-item
          .task-detail__meta-label 作成日時
          .task-detail__meta-value
            | {{ formatDate(task.created_at, 'YYYY-MM-DD HH:mm') }}
        
        .task-detail__meta-item(v-if="task.updated_at !== task.created_at")
          .task-detail__meta-label 更新日時
          .task-detail__meta-value
            | {{ formatDate(task.updated_at, 'YYYY-MM-DD HH:mm') }}
    
    .task-detail__children(v-if="hasChildren")
      .task-detail__section
        .task-detail__section-header
          h3.task-detail__section-title サブタスク
          BaseButton(
            variant="ghost"
            size="sm"
            @click="handleCreateSubtask"
          )
            | ➕ 追加
        
        .task-detail__subtasks
          .task-detail__subtask(
            v-for="child in task.children"
            :key="child.id"
            :class="{ 'task-detail__subtask--completed': child.is_completed === 1 }"
          )
            .checkbox
              input(
                type="checkbox"
                :checked="child.is_completed === 1"
                @change="handleSubtaskToggle(child.id)"
              )
              .checkbox__mark
            
            .task-detail__subtask-content(@click="openSubtask(child)")
              .task-detail__subtask-title {{ child.title }}
              .task-detail__subtask-meta(v-if="child.due_date")
                | 📅 {{ formatDate(child.due_date, 'MM/DD') }}
            
            .task-detail__subtask-actions
              BaseButton(
                variant="ghost"
                size="sm"
                @click="editSubtask(child)"
              )
                | ✏️
              
              BaseButton(
                variant="ghost"
                size="sm"
                @click="deleteSubtask(child.id)"
              )
                | 🗑️
</template>

<script setup>
import { computed } from 'vue'
import { formatDate, getDueDateStatus } from '@/utils/helpers'
import BaseModal from '@/components/common/BaseModal.vue'
import BaseButton from '@/components/common/BaseButton.vue'

const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
  },
  task: {
    type: Object,
    default: null
  }
})

const emit = defineEmits([
  'update:modelValue',
  'close',
  'toggle',
  'edit',
  'delete',
  'create-subtask',
  'edit-subtask',
  'delete-subtask',
  'open-subtask'
])

const isVisible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

const hasChildren = computed(() => {
  return props.task?.children && props.task.children.length > 0
})

const dueDateStatus = computed(() => {
  if (!props.task?.due_date) return 'none'
  return getDueDateStatus(props.task.due_date, props.task.is_completed === 1)
})

const dueDateClasses = computed(() => {
  return [
    'task-detail__due-date',
    {
      [`task-detail__due-date--${dueDateStatus.value}`]: dueDateStatus.value !== 'none'
    }
  ]
})

const priorityLabel = computed(() => {
  const labels = {
    high: '高',
    medium: '中',
    low: '低'
  }
  return labels[props.task?.priority] || ''
})

const formatDueDate = (date) => {
  return formatDate(date, 'relative')
}

const handleClose = () => {
  emit('close')
  emit('update:modelValue', false)
}

const handleToggle = () => {
  emit('toggle', props.task.id)
}

const handleEdit = () => {
  emit('edit', props.task)
}

const handleDelete = () => {
  if (confirm('このタスクを削除してもよろしいですか？')) {
    emit('delete', props.task.id)
    handleClose()
  }
}

const handleCreateSubtask = () => {
  emit('create-subtask', props.task)
}

const handleSubtaskToggle = (subtaskId) => {
  emit('toggle', subtaskId)
}

const editSubtask = (subtask) => {
  emit('edit-subtask', subtask)
}

const deleteSubtask = (subtaskId) => {
  if (confirm('このサブタスクを削除してもよろしいですか？')) {
    emit('delete-subtask', subtaskId)
  }
}

const openSubtask = (subtask) => {
  emit('open-subtask', subtask)
}
</script>

<style lang="scss" scoped>
.task-detail {
  &__header {
    @include flex-between;
    align-items: center;
    margin-bottom: $spacing-6;
    padding-bottom: $spacing-4;
    border-bottom: 1px solid $gray-200;
  }
  
  &__status {
    @include flex-start;
    align-items: center;
    gap: $spacing-3;
  }
  
  &__completion-text {
    font-size: $font-size-base;
    font-weight: 500;
    color: $gray-700;
  }
  
  &__actions {
    @include flex-start;
    gap: $spacing-2;
  }
  
  &__content {
    margin-bottom: $spacing-6;
  }
  
  &__section {
    margin-bottom: $spacing-6;
    
    &:last-child {
      margin-bottom: 0;
    }
  }
  
  &__section-header {
    @include flex-between;
    align-items: center;
    margin-bottom: $spacing-4;
  }
  
  &__section-title {
    font-size: $font-size-lg;
    font-weight: 600;
    color: $gray-900;
    margin: 0;
  }
  
  &__description {
    font-size: $font-size-base;
    color: $gray-700;
    line-height: 1.6;
    white-space: pre-wrap;
  }
  
  &__meta {
    display: grid;
    gap: $spacing-3;
  }
  
  &__meta-item {
    @include flex-start;
    gap: $spacing-4;
    
    @include mobile {
      flex-direction: column;
      gap: $spacing-1;
    }
  }
  
  &__meta-label {
    font-size: $font-size-sm;
    font-weight: 600;
    color: $gray-600;
    min-width: 80px;
  }
  
  &__meta-value {
    font-size: $font-size-sm;
    color: $gray-900;
  }
  
  &__priority {
    display: inline-block;
    padding: $spacing-1 $spacing-2;
    border-radius: $border-radius-full;
    font-size: $font-size-xs;
    font-weight: 500;
    
    &--high {
      background-color: rgba($error-color, 0.1);
      color: $error-color;
    }
    
    &--medium {
      background-color: rgba($warning-color, 0.1);
      color: $warning-color;
    }
    
    &--low {
      background-color: rgba($success-color, 0.1);
      color: $success-color;
    }
  }
  
  &__due-date {
    &--overdue {
      color: $error-color;
    }
    
    &--today {
      color: $warning-color;
    }
    
    &--upcoming {
      color: $info-color;
    }
  }
  
  &__subtasks {
    display: grid;
    gap: $spacing-3;
  }
  
  &__subtask {
    @include flex-start;
    align-items: center;
    gap: $spacing-3;
    padding: $spacing-3;
    border: 1px solid $gray-200;
    border-radius: $border-radius-md;
    transition: all $transition-base;
    
    &:hover {
      border-color: $gray-300;
      background-color: $gray-50;
    }
    
    &--completed {
      opacity: 0.7;
      
      .task-detail__subtask-title {
        text-decoration: line-through;
        color: $gray-500;
      }
    }
  }
  
  &__subtask-content {
    flex: 1;
    cursor: pointer;
  }
  
  &__subtask-title {
    font-size: $font-size-sm;
    font-weight: 500;
    color: $gray-900;
    margin: 0 0 $spacing-1;
  }
  
  &__subtask-meta {
    font-size: $font-size-xs;
    color: $gray-500;
  }
  
  &__subtask-actions {
    @include flex-start;
    gap: $spacing-1;
    opacity: 0;
    transition: opacity $transition-base;
  }
  
  &__subtask:hover &__subtask-actions {
    opacity: 1;
  }
}
</style>
