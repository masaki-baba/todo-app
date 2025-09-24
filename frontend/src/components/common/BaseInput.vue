<template lang="pug">
.form-group
  label.form-group__label(v-if="label" :for="inputId")
    | {{ label }}
    span.text-error(v-if="required") *
  
  .input-wrapper(:class="wrapperClasses")
    .input-wrapper__icon(v-if="$slots.icon")
      slot(name="icon")
    
    component(
      :is="inputComponent"
      :id="inputId"
      :class="inputClasses"
      :type="type"
      :placeholder="placeholder"
      :disabled="disabled"
      :readonly="readonly"
      :value="modelValue"
      :rows="rows"
      @input="handleInput"
      @blur="handleBlur"
      @focus="handleFocus"
      v-bind="$attrs"
    )
    
    .input-wrapper__clear(
      v-if="clearable && modelValue && !disabled"
      @click="clearInput"
    )
      | ✕
  
  .form-group__help(v-if="help")
    | {{ help }}
  
  .form-group__error(v-if="error")
    | {{ error }}
</template>

<script setup>
import { computed, ref } from 'vue'

const props = defineProps({
  modelValue: {
    type: [String, Number],
    default: ''
  },
  type: {
    type: String,
    default: 'text'
  },
  label: {
    type: String,
    default: ''
  },
  placeholder: {
    type: String,
    default: ''
  },
  help: {
    type: String,
    default: ''
  },
  error: {
    type: String,
    default: ''
  },
  size: {
    type: String,
    default: 'base',
    validator: (value) => ['sm', 'base', 'lg'].includes(value)
  },
  disabled: {
    type: Boolean,
    default: false
  },
  readonly: {
    type: Boolean,
    default: false
  },
  required: {
    type: Boolean,
    default: false
  },
  clearable: {
    type: Boolean,
    default: false
  },
  rows: {
    type: Number,
    default: 3
  }
})

const emit = defineEmits(['update:modelValue', 'blur', 'focus', 'clear'])

const inputId = ref(`input-${Math.random().toString(36).substr(2, 9)}`)

const inputComponent = computed(() => {
  return props.type === 'textarea' ? 'textarea' : 'input'
})

const wrapperClasses = computed(() => {
  return [
    'input-wrapper',
    {
      'input-wrapper--with-icon': !!props.$slots?.icon,
      'input-wrapper--error': !!props.error,
      'input-wrapper--disabled': props.disabled
    }
  ]
})

const inputClasses = computed(() => {
  return [
    props.type === 'textarea' ? 'textarea' : 'input',
    {
      [`input--${props.size}`]: props.size !== 'base',
      'input--error': !!props.error
    }
  ]
})

const handleInput = (event) => {
  emit('update:modelValue', event.target.value)
}

const handleBlur = (event) => {
  emit('blur', event)
}

const handleFocus = (event) => {
  emit('focus', event)
}

const clearInput = () => {
  emit('update:modelValue', '')
  emit('clear')
}
</script>

<style lang="scss" scoped>
.input-wrapper {
  position: relative;
  
  &__icon {
    position: absolute;
    left: $spacing-3;
    top: 50%;
    transform: translateY(-50%);
    color: $gray-400;
    pointer-events: none;
    z-index: 1;
  }
  
  &--with-icon {
    .input,
    .textarea {
      padding-left: $spacing-10;
    }
  }
  
  &__clear {
    position: absolute;
    right: $spacing-3;
    top: 50%;
    transform: translateY(-50%);
    width: 16px;
    height: 16px;
    @include flex-center;
    color: $gray-400;
    cursor: pointer;
    font-size: $font-size-xs;
    border-radius: $border-radius-full;
    transition: all $transition-fast;
    
    &:hover {
      background-color: $gray-200;
      color: $gray-600;
    }
  }
  
  &--error {
    .input-wrapper__icon {
      color: $error-color;
    }
  }
  
  &--disabled {
    .input-wrapper__icon {
      color: $gray-300;
    }
  }
}
</style>
