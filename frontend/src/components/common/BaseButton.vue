<template lang="pug">
button.btn(
  :class="buttonClasses"
  :disabled="disabled || loading"
  :type="type"
  @click="handleClick"
)
  .btn__content(v-if="!loading")
    slot(name="icon" v-if="$slots.icon")
    span(v-if="$slots.default")
      slot
  .btn__loading(v-if="loading")
    .btn__spinner
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  variant: {
    type: String,
    default: 'primary',
    validator: (value) => ['primary', 'secondary', 'danger', 'ghost', 'link'].includes(value)
  },
  size: {
    type: String,
    default: 'base',
    validator: (value) => ['sm', 'base', 'lg', 'xl'].includes(value)
  },
  type: {
    type: String,
    default: 'button'
  },
  disabled: {
    type: Boolean,
    default: false
  },
  loading: {
    type: Boolean,
    default: false
  },
  full: {
    type: Boolean,
    default: false
  },
  circle: {
    type: Boolean,
    default: false
  },
  icon: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['click'])

const buttonClasses = computed(() => {
  return [
    'btn',
    `btn--${props.variant}`,
    {
      [`btn--${props.size}`]: props.size !== 'base',
      'btn--full': props.full,
      'btn--circle': props.circle,
      'btn--icon': props.icon,
      'btn--loading': props.loading
    }
  ]
})

const handleClick = (event) => {
  if (!props.disabled && !props.loading) {
    emit('click', event)
  }
}
</script>

<style lang="scss" scoped>
.btn {
  &__content {
    @include flex-center;
    gap: $spacing-2;
  }
  
  &__loading {
    @include flex-center;
  }
  
  &__spinner {
    width: 16px;
    height: 16px;
    border: 2px solid currentColor;
    border-top-color: transparent;
    border-radius: $border-radius-full;
    animation: spin 0.8s linear infinite;
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
