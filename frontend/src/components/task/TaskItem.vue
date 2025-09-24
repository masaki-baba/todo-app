<template lang="pug">
.task-card(:class="taskClasses" @click="handleClick")
  .task-card__header
    .checkbox.task-card__checkbox
      input(
        type="checkbox"
        :checked="task.is_completed === 1"
        @change="handleToggle"
        @click.stop
      )
      .checkbox__mark
    
    .task-card__content
      h3.task-card__title(:class="{ 'task-card__title--completed': isCompleted }")
        | {{ task.title }}
      
      p.task-card__description(
        v-if="task.description"
        :class="{ 'task-card__description--completed': isCompleted }"
      )
        | {{ task.description }}
      
      .task-card__meta
        .task-card__due-date(
          v-if="task.due_date"
          :class="dueDateClasses"
        )
          | 📅 {{ formatDueDate(task.due_date) }}
        
        .task-card__priority(
          v-if="task.priority"
          :class="`task-card__priority--${task.priority}`"
        )
          | {{ priorityLabel }}
    
    .task-card__actions
      BaseButton.task-card__action-btn(
        variant="ghost"
        size="sm"
        @click.stop="handleEdit"
        title="編集"
      )
        | ✏️
      
      BaseButton.task-card__action-btn(
        variant="ghost"
        size="sm"
        @click.stop="handleCreateSubtask"
        title="サブタスクを追加"
      )
        | ➕
      
      BaseButton.task-card__action-btn(
        variant="ghost"
        size="sm"
        @click.stop="handleDelete"
        title="削除"
      )
        | 🗑️
  
  .task-card__children(v-if="hasChildren && showChildren")
    TaskItem(
      v-for="child in task.children"
      :key="child.id"
      :task="child"
      :view-mode="viewMode"
      class="task-card--child"
      @toggle="$emit('toggle', $event)"
      @edit="$emit('edit', $event)"
      @delete="$emit('delete', $event)"
      @create-subtask="$emit('create-subtask', $event)"
    )
</template>

<script setup>
import { computed } from 'vue'
import { formatDate, getDueDateStatus } from '@/utils/helpers'
import BaseButton from '@/components/common/BaseButton.vue'

const props = defineProps({
  task: {
    type: Object,
    required: true
  },
  viewMode: {
    type: String,
    default: 'list'
  },
  showChildren: {
    type: Boolean,
    default: true
  }
})

const emit = defineEmits(['toggle', 'edit', 'delete', 'create-subtask', 'click'])

const isCompleted = computed(() => props.task.is_completed === 1)

const hasChildren = computed(() => {
  return props.task.children && props.task.children.length > 0
})

const taskClasses = computed(() => {
  return [
    'task-card',
    {
      'task-card--completed': isCompleted.value,
      [`task-card--${props.viewMode}`]: true
    }
  ]
})

const dueDateStatus = computed(() => {
  return getDueDateStatus(props.task.due_date, isCompleted.value)
})

const dueDateClasses = computed(() => {
  return [
    'task-card__due-date',
    {
      [`task-card__due-date--${dueDateStatus.value}`]: dueDateStatus.value !== 'none'
    }
  ]
})

const priorityLabel = computed(() => {
  const labels = {
    high: '高',
    medium: '中',
    low: '低'
  }
  return labels[props.task.priority] || ''
})

const formatDueDate = (date) => {
  return formatDate(date, 'relative')
}

const handleToggle = () => {
  emit('toggle', props.task.id)
}

const handleEdit = () => {
  emit('edit', props.task)
}

const handleDelete = () => {
  emit('delete', props.task.id)
}

const handleCreateSubtask = () => {
  emit('create-subtask', props.task)
}

const handleClick = () => {
  emit('click', props.task)
}
</script>

<style lang="scss" scoped>
.task-card {
  // スタイルは_cards.scssで定義済み
  
  &__priority {
    font-size: $font-size-xs;
    padding: $spacing-1 $spacing-2;
    border-radius: $border-radius-full;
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
  
  &--grid {
    .task-card__content {
      min-height: 120px;
    }
    
    .task-card__description {
      @include text-clamp(4);
    }
  }
  
  &--list {
    .task-card__header {
      @include flex-start;
      align-items: flex-start;
    }
    
    .task-card__content {
      flex: 1;
      margin-right: $spacing-4;
    }
    
    .task-card__actions {
      flex-shrink: 0;
    }
  }
}
</style>
