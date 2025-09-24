<template lang="pug">
.loading-spinner(:class="spinnerClasses")
  .loading-spinner__circle
  .loading-spinner__text(v-if="text") {{ text }}
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  size: {
    type: String,
    default: 'base',
    validator: (value) => ['sm', 'base', 'lg', 'xl'].includes(value)
  },
  text: {
    type: String,
    default: ''
  },
  overlay: {
    type: Boolean,
    default: false
  }
})

const spinnerClasses = computed(() => {
  return [
    'loading-spinner',
    `loading-spinner--${props.size}`,
    {
      'loading-spinner--overlay': props.overlay
    }
  ]
})
</script>

<style lang="scss" scoped>
.loading-spinner {
  @include flex-column-center;
  gap: $spacing-3;
  
  &--overlay {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background-color: rgba($white, 0.8);
    backdrop-filter: blur(2px);
    z-index: $z-modal;
  }
  
  &__circle {
    border-radius: $border-radius-full;
    border: 3px solid $gray-200;
    border-top-color: $primary-color;
    animation: spin 1s linear infinite;
  }
  
  &--sm &__circle {
    width: 20px;
    height: 20px;
    border-width: 2px;
  }
  
  &--base &__circle {
    width: 32px;
    height: 32px;
  }
  
  &--lg &__circle {
    width: 48px;
    height: 48px;
    border-width: 4px;
  }
  
  &--xl &__circle {
    width: 64px;
    height: 64px;
    border-width: 5px;
  }
  
  &__text {
    font-size: $font-size-sm;
    color: $gray-600;
    text-align: center;
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
