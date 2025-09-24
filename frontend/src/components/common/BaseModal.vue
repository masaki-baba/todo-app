<template lang="pug">
teleport(to="body")
  transition(name="modal" appear)
    .modal(v-if="modelValue" @click="handleBackdropClick")
      .modal__backdrop
      .modal__content(:class="modalClasses" @click.stop)
        .modal__header(v-if="$slots.header || title")
          .modal__title(v-if="title") {{ title }}
          slot(name="header")
          button.modal__close(@click="close")
            | ✕
        
        .modal__body
          slot
        
        .modal__footer(v-if="$slots.footer")
          slot(name="footer")
</template>

<script setup>
import { computed, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
  },
  title: {
    type: String,
    default: ''
  },
  size: {
    type: String,
    default: 'base',
    validator: (value) => ['sm', 'base', 'lg', 'xl', 'full'].includes(value)
  },
  persistent: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue', 'close'])

const modalClasses = computed(() => {
  return [
    'modal__content',
    {
      [`modal--${props.size}`]: props.size !== 'base'
    }
  ]
})

const close = () => {
  emit('update:modelValue', false)
  emit('close')
}

const handleBackdropClick = () => {
  if (!props.persistent) {
    close()
  }
}

const handleEscape = (event) => {
  if (event.key === 'Escape' && props.modelValue && !props.persistent) {
    close()
  }
}

onMounted(() => {
  document.addEventListener('keydown', handleEscape)
  if (props.modelValue) {
    document.body.style.overflow = 'hidden'
  }
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleEscape)
  document.body.style.overflow = ''
})
</script>

<style lang="scss" scoped>
// モーダルスタイルは_modals.scssで定義済み
</style>
