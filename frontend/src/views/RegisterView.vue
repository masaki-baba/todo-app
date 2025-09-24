<template lang="pug">
.register-page
  .register-container
    .register-card
      .register-header
        .register-logo
          | 📝 ToDoApp
        h1.register-title 新規登録
        p.register-subtitle アカウントを作成してください
      
      .register-form-container
        form.register-form(@submit.prevent="handleRegister")
          .form-group
            BaseInput(
              v-model="form.name"
              type="text"
              label="お名前"
              placeholder="山田太郎"
              :error="errors.name"
              required
              autocomplete="name"
            )
          
          .form-group
            BaseInput(
              v-model="form.email"
              type="email"
              label="メールアドレス"
              placeholder="your@email.com"
              :error="errors.email"
              required
              autocomplete="email"
            )
          
          .form-group
            BaseInput(
              v-model="form.password"
              type="password"
              label="パスワード"
              placeholder="パスワードを入力"
              :error="errors.password"
              required
              autocomplete="new-password"
            )
          
          .form-group
            BaseInput(
              v-model="form.passwordConfirm"
              type="password"
              label="パスワード確認"
              placeholder="パスワードを再入力"
              :error="errors.passwordConfirm"
              required
              autocomplete="new-password"
            )
          
          .form-options
            label.checkbox-label
              input(
                type="checkbox"
                v-model="form.agreeTerms"
              )
              .checkbox-mark
              span 
                | 利用規約
                router-link.terms-link(to="/terms") に同意する
          
          .form-actions
            BaseButton(
              type="submit"
              variant="primary"
              size="lg"
              :loading="isLoading"
              :disabled="!isFormValid"
              block
            )
              | アカウント作成
        
        .register-divider
          span または
        
        .register-login
          p 既にアカウントをお持ちの方は
          router-link.login-link(to="/login")
            | ログイン
      
      .register-error(v-if="errorMessage")
        .error-icon ⚠️
        .error-text {{ errorMessage }}
      
      .register-success(v-if="successMessage")
        .success-icon ✅
        .success-text {{ successMessage }}
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { showSuccessMessage, showErrorMessage } from '@/utils/helpers'
import BaseInput from '@/components/common/BaseInput.vue'
import BaseButton from '@/components/common/BaseButton.vue'

const router = useRouter()
const authStore = useAuthStore()

const form = ref({
  name: '',
  email: '',
  password: '',
  passwordConfirm: '',
  agreeTerms: false
})

const errors = ref({
  name: '',
  email: '',
  password: '',
  passwordConfirm: ''
})

const isLoading = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const isFormValid = computed(() => {
  return form.value.name && 
         form.value.email && 
         form.value.password && 
         form.value.passwordConfirm &&
         form.value.agreeTerms &&
         !errors.value.name &&
         !errors.value.email && 
         !errors.value.password &&
         !errors.value.passwordConfirm
})

const validateForm = () => {
  errors.value = {
    name: '',
    email: '',
    password: '',
    passwordConfirm: ''
  }
  
  // 名前のバリデーション
  if (!form.value.name) {
    errors.value.name = 'お名前は必須です'
  } else if (form.value.name.length < 2) {
    errors.value.name = 'お名前は2文字以上で入力してください'
  }
  
  // メールアドレスのバリデーション
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!form.value.email) {
    errors.value.email = 'メールアドレスは必須です'
  } else if (!emailRegex.test(form.value.email)) {
    errors.value.email = '有効なメールアドレスを入力してください'
  }
  
  // パスワードのバリデーション
  if (!form.value.password) {
    errors.value.password = 'パスワードは必須です'
  } else if (form.value.password.length < 8) {
    errors.value.password = 'パスワードは8文字以上で入力してください'
  } else if (!/(?=.*[a-z])(?=.*[A-Z])(?=.*\d)/.test(form.value.password)) {
    errors.value.password = 'パスワードは大文字・小文字・数字を含む必要があります'
  }
  
  // パスワード確認のバリデーション
  if (!form.value.passwordConfirm) {
    errors.value.passwordConfirm = 'パスワード確認は必須です'
  } else if (form.value.password !== form.value.passwordConfirm) {
    errors.value.passwordConfirm = 'パスワードが一致しません'
  }
  
  return !errors.value.name &&
         !errors.value.email && 
         !errors.value.password &&
         !errors.value.passwordConfirm
}

const handleRegister = async () => {
  if (!validateForm()) {
    return
  }
  
  if (!form.value.agreeTerms) {
    errorMessage.value = '利用規約に同意してください'
    return
  }
  
  isLoading.value = true
  errorMessage.value = ''
  successMessage.value = ''
  
  try {
    await authStore.register({
      name: form.value.name,
      email: form.value.email,
      password: form.value.password,
      password_confirmation: form.value.passwordConfirm
    })
    
    successMessage.value = 'アカウントが作成されました'
    showSuccessMessage('アカウントが作成されました')
    
    // 登録成功後、ログインページにリダイレクト
    setTimeout(() => {
      router.push('/login?message=registered')
    }, 1500)
    
  } catch (error) {
    console.error('Register error:', error)
    
    // エラーメッセージの設定
    if (error.response?.status === 422) {
      const validationErrors = error.response.data?.errors
      if (validationErrors) {
        if (validationErrors.email) {
          errors.value.email = validationErrors.email[0]
        }
        if (validationErrors.password) {
          errors.value.password = validationErrors.password[0]
        }
        errorMessage.value = '入力内容に不備があります'
      } else {
        errorMessage.value = '入力内容に不備があります'
      }
    } else if (error.response?.status === 409) {
      errorMessage.value = 'このメールアドレスは既に登録されています'
      errors.value.email = 'このメールアドレスは既に使用されています'
    } else if (error.response?.status >= 500) {
      errorMessage.value = 'サーバーエラーが発生しました。しばらく時間をおいて再度お試しください'
    } else {
      errorMessage.value = 'アカウント作成に失敗しました。再度お試しください'
    }
    
    showErrorMessage(errorMessage.value)
  } finally {
    isLoading.value = false
  }
}

// ページ読み込み時の処理
onMounted(() => {
  // 既にログイン済みの場合はタスクリストページにリダイレクト
  if (authStore.isAuthenticated) {
    router.push('/tasks')
  }
})
</script>

<style lang="scss" scoped>
.register-page {
  min-height: 100vh;
  @include flex-center;
  background: linear-gradient(135deg, $primary-50 0%, $primary-100 100%);
  padding: $spacing-4;
}

.register-container {
  width: 100%;
  max-width: 450px;
}

.register-card {
  background: white;
  border-radius: $border-radius-xl;
  box-shadow: $shadow-xl;
  padding: $spacing-8;
  
  @include mobile {
    padding: $spacing-6;
  }
}

.register-header {
  text-align: center;
  margin-bottom: $spacing-8;
}

.register-logo {
  font-size: $font-size-3xl;
  margin-bottom: $spacing-4;
}

.register-title {
  font-size: $font-size-2xl;
  font-weight: 700;
  color: $gray-900;
  margin: 0 0 $spacing-2;
}

.register-subtitle {
  font-size: $font-size-base;
  color: $gray-600;
  margin: 0;
}

.register-form-container {
  margin-bottom: $spacing-6;
}

.register-form {
  .form-group {
    margin-bottom: $spacing-5;
  }
  
  .form-options {
    margin-bottom: $spacing-6;
  }
  
  .checkbox-label {
    @include flex-start;
    align-items: flex-start;
    gap: $spacing-2;
    font-size: $font-size-sm;
    color: $gray-700;
    cursor: pointer;
    line-height: 1.5;
    
    input[type="checkbox"] {
      display: none;
      
      &:checked + .checkbox-mark {
        background-color: $primary-600;
        border-color: $primary-600;
        
        &::after {
          opacity: 1;
        }
      }
    }
  }
  
  .checkbox-mark {
    width: 16px;
    height: 16px;
    border: 2px solid $gray-300;
    border-radius: $border-radius-sm;
    position: relative;
    transition: all $transition-base;
    flex-shrink: 0;
    margin-top: 2px;
    
    &::after {
      content: '✓';
      position: absolute;
      top: -2px;
      left: 1px;
      color: white;
      font-size: 12px;
      opacity: 0;
      transition: opacity $transition-base;
    }
  }
  
  .terms-link {
    color: $primary-600;
    text-decoration: none;
    
    &:hover {
      text-decoration: underline;
    }
  }
  
  .form-actions {
    margin-bottom: $spacing-6;
  }
}

.register-divider {
  text-align: center;
  margin: $spacing-6 0;
  position: relative;
  
  &::before {
    content: '';
    position: absolute;
    top: 50%;
    left: 0;
    right: 0;
    height: 1px;
    background-color: $gray-200;
  }
  
  span {
    background: white;
    padding: 0 $spacing-4;
    color: $gray-500;
    font-size: $font-size-sm;
  }
}

.register-login {
  text-align: center;
  
  p {
    font-size: $font-size-sm;
    color: $gray-600;
    margin: 0 0 $spacing-2;
  }
}

.login-link {
  font-size: $font-size-sm;
  font-weight: 600;
  color: $primary-600;
  text-decoration: none;
  
  &:hover {
    text-decoration: underline;
  }
}

.register-error,
.register-success {
  @include flex-start;
  align-items: center;
  gap: $spacing-2;
  padding: $spacing-3;
  border-radius: $border-radius-md;
  margin-top: $spacing-4;
  font-size: $font-size-sm;
}

.register-error {
  background-color: rgba($error-color, 0.1);
  border: 1px solid rgba($error-color, 0.2);
  color: $error-color;
}

.register-success {
  background-color: rgba($success-color, 0.1);
  border: 1px solid rgba($success-color, 0.2);
  color: $success-color;
}

.error-icon,
.success-icon {
  font-size: $font-size-base;
}

.error-text,
.success-text {
  flex: 1;
}
</style>
