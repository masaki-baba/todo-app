<template lang="pug">
BaseModal(
  v-model="isVisible"
  :title="modalTitle"
  size="lg"
  @close="handleClose"
)
  form.task-form(@submit.prevent="handleSubmit")
    .task-form__content
      BaseInput(
        v-model="formData.title"
        label="タスク名"
        placeholder="タスク名を入力してください"
        required
        :error="errors.title"
        @blur="validateField('title')"
      )
      
      BaseInput(
        v-model="formData.description"
        type="textarea"
        label="説明"
        placeholder="タスクの詳細を入力してください（任意）"
        :rows="4"
        :error="errors.description"
      )
      
      .task-form__row
        BaseInput(
          v-model="formData.due_date"
          type="date"
          label="期限日"
          :error="errors.due_date"
        )
        
        .form-group
          label.form-group__label 優先度
          select.select(v-model="formData.priority")
            option(value="") 選択してください
            option(value="high") 高
            option(value="medium") 中
            option(value="low") 低
      
      .task-form__parent(v-if="parentTask")
        .task-form__parent-info
          .task-form__parent-label 親タスク
          .task-form__parent-title {{ parentTask.title }}
  
  template(#footer)
    .task-form__footer
      BaseButton(
        variant="secondary"
        @click="handleClose"
      )
        | キャンセル
      
      BaseButton(
        type="submit"
        variant="primary"
        :loading="loading"
        @click="handleSubmit"
      )
        | {{ submitLabel }}
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { validators } from '@/utils/helpers'
import BaseModal from '@/components/common/BaseModal.vue'
import BaseButton from '@/components/common/BaseButton.vue'
import BaseInput from '@/components/common/BaseInput.vue'

const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
  },
  task: {
    type: Object,
    default: null
  },
  parentTask: {
    type: Object,
    default: null
  },
  mode: {
    type: String,
    default: 'create',
    validator: (value) => ['create', 'edit'].includes(value)
  }
})

const emit = defineEmits(['update:modelValue', 'submit', 'close'])

const loading = ref(false)
const errors = ref({})

const formData = ref({
  title: '',
  description: '',
  due_date: '',
  priority: '',
  parent_id: null
})

const isVisible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

const modalTitle = computed(() => {
  if (props.mode === 'edit') {
    return 'タスクを編集'
  }
  return props.parentTask ? 'サブタスクを作成' : '新しいタスクを作成'
})

const submitLabel = computed(() => {
  return props.mode === 'edit' ? '更新' : '作成'
})

const resetForm = () => {
  formData.value = {
    title: '',
    description: '',
    due_date: '',
    priority: '',
    parent_id: props.parentTask?.id || null
  }
  errors.value = {}
}

const loadTaskData = () => {
  if (props.task) {
    formData.value = {
      title: props.task.title || '',
      description: props.task.description || '',
      due_date: props.task.due_date ? props.task.due_date.split('T')[0] : '',
      priority: props.task.priority || '',
      parent_id: props.task.parent_id || null
    }
  }
}

const validateField = (field) => {
  errors.value[field] = ''
  
  switch (field) {
    case 'title':
      if (!validators.required(formData.value.title)) {
        errors.value.title = 'タスク名は必須です'
      } else if (!validators.maxLength(formData.value.title, 100)) {
        errors.value.title = 'タスク名は100文字以内で入力してください'
      }
      break
    
    case 'description':
      if (!validators.maxLength(formData.value.description, 500)) {
        errors.value.description = '説明は500文字以内で入力してください'
      }
      break
    
    case 'due_date':
      if (formData.value.due_date) {
        const selectedDate = new Date(formData.value.due_date)
        const today = new Date()
        today.setHours(0, 0, 0, 0)
        
        if (selectedDate < today) {
          errors.value.due_date = '期限日は今日以降の日付を選択してください'
        }
      }
      break
  }
}

const validateForm = () => {
  validateField('title')
  validateField('description')
  validateField('due_date')
  
  return Object.keys(errors.value).every(key => !errors.value[key])
}

const handleSubmit = async () => {
  if (!validateForm()) {
    return
  }
  
  loading.value = true
  
  try {
    const submitData = {
      ...formData.value,
      due_date: formData.value.due_date || null
    }
    
    emit('submit', submitData)
  } finally {
    loading.value = false
  }
}

const handleClose = () => {
  emit('close')
  emit('update:modelValue', false)
}

// モーダルが開かれた時の処理
watch(() => props.modelValue, (newValue) => {
  if (newValue) {
    if (props.mode === 'edit' && props.task) {
      loadTaskData()
    } else {
      resetForm()
    }
  }
})

// 親タスクが変更された時の処理
watch(() => props.parentTask, (newParent) => {
  if (newParent) {
    formData.value.parent_id = newParent.id
  }
})
</script>

<style lang="scss" scoped>
.task-form {
  &__content {
    display: grid;
    gap: $spacing-4;
  }
  
  &__row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: $spacing-4;
    
    @include mobile {
      grid-template-columns: 1fr;
    }
  }
  
  &__parent {
    @include card;
    padding: $spacing-4;
    background-color: $gray-50;
    border-left: 3px solid $primary-color;
  }
  
  &__parent-label {
    font-size: $font-size-sm;
    font-weight: 600;
    color: $gray-700;
    margin-bottom: $spacing-1;
  }
  
  &__parent-title {
    font-size: $font-size-base;
    color: $gray-900;
  }
  
  &__footer {
    @include flex-between;
    gap: $spacing-3;
    
    @include mobile {
      flex-direction: column-reverse;
      
      .btn {
        width: 100%;
      }
    }
  }
}
</style>
