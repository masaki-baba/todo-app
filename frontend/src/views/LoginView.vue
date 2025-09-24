<template lang="pug">
.login-page
  .login-container
    .login-card
      .login-header
        .login-logo
          | 📝 ToDoApp
        h1.login-title ログイン
        p.login-subtitle アカウントにサインインしてください
      
      .login-form-container
        form.login-form(@submit.prevent="handleLogin")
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
              autocomplete="current-password"
            )
          
          .form-options
            label.checkbox-label
              input(
                type="checkbox"
                v-model="form.remember"
              )
              .checkbox-mark
              span ログイン状態を保持する
            
            router-link.forgot-password(to="/forgot-password")
              | パスワードを忘れた方
          
          .form-actions
            BaseButton(
              type="submit"
              variant="primary"
              size="lg"
              :loading="isLoading"
              :disabled="!isFormValid"
              block
            )
              | ログイン
        
        .login-divider
          span または
        
        .login-register
          p アカウントをお持ちでない方は
          router-link.register-link(to="/register")
            | 新規登録
      
      .login-error(v-if="errorMessage")
        .error-icon ⚠️
        .error-text {{ errorMessage }}
      
      .login-success(v-if="successMessage")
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
  email: '',
  password: '',
  remember: false
})

const errors = ref({
  email: '',
  password: ''
})

const isLoading = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const isFormValid = computed(() => {
  return form.value.email && 
         form.value.password && 
         !errors.value.email && 
         !errors.value.password
})

const validateForm = () => {
  errors.value = {
    email: '',
    password: ''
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
  } else if (form.value.password.length < 6) {
    errors.value.password = 'パスワードは6文字以上で入力してください'
  }
  
  return !errors.value.email && !errors.value.password
}

const handleLogin = async () => {
  if (!validateForm()) {
    return
  }
  
  isLoading.value = true
  errorMessage.value = ''
  successMessage.value = ''
  
  try {
    await authStore.login({
      email: form.value.email,
      password: form.value.password,
      remember: form.value.remember
    })
    
    successMessage.value = 'ログインに成功しました'
    showSuccessMessage('ログインに成功しました')
    
    // ログイン成功後、タスクリストページにリダイレクト
    setTimeout(() => {
      router.push('/tasks')
    }, 1000)
    
  } catch (error) {
    console.error('Login error:', error)
    
    // エラーメッセージの設定
    if (error.response?.status === 401) {
      errorMessage.value = 'メールアドレスまたはパスワードが間違っています'
    } else if (error.response?.status === 422) {
      errorMessage.value = '入力内容に不備があります'
    } else if (error.response?.status >= 500) {
      errorMessage.value = 'サーバーエラーが発生しました。しばらく時間をおいて再度お試しください'
    } else {
      errorMessage.value = 'ログインに失敗しました。再度お試しください'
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
  
  // URLパラメータからメッセージを取得
  const urlParams = new URLSearchParams(window.location.search)
  const message = urlParams.get('message')
  
  if (message === 'logout') {
    successMessage.value = 'ログアウトしました'
    showSuccessMessage('ログアウトしました')
  } else if (message === 'registered') {
    successMessage.value = 'アカウントが作成されました。ログインしてください'
    showSuccessMessage('アカウントが作成されました')
  }
})
</script>

<style lang="scss" scoped>
.login-page {
  min-height: 100vh;
  @include flex-center;
  background: linear-gradient(135deg, $primary-50 0%, $primary-100 100%);
  padding: $spacing-4;
}

.login-container {
  width: 100%;
  max-width: 400px;
}

.login-card {
  background: white;
  border-radius: $border-radius-xl;
  box-shadow: $shadow-xl;
  padding: $spacing-8;
  
  @include mobile {
    padding: $spacing-6;
  }
}

.login-header {
  text-align: center;
  margin-bottom: $spacing-8;
}

.login-logo {
  font-size: $font-size-3xl;
  margin-bottom: $spacing-4;
}

.login-title {
  font-size: $font-size-2xl;
  font-weight: 700;
  color: $gray-900;
  margin: 0 0 $spacing-2;
}

.login-subtitle {
  font-size: $font-size-base;
  color: $gray-600;
  margin: 0;
}

.login-form-container {
  margin-bottom: $spacing-6;
}

.login-form {
  .form-group {
    margin-bottom: $spacing-6;
  }
  
  .form-options {
    @include flex-between;
    align-items: center;
    margin-bottom: $spacing-6;
    
    @include mobile {
      flex-direction: column;
      align-items: flex-start;
      gap: $spacing-3;
    }
  }
  
  .checkbox-label {
    @include flex-start;
    align-items: center;
    gap: $spacing-2;
    font-size: $font-size-sm;
    color: $gray-700;
    cursor: pointer;
    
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
  
  .forgot-password {
    font-size: $font-size-sm;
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

.login-divider {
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

.login-register {
  text-align: center;
  
  p {
    font-size: $font-size-sm;
    color: $gray-600;
    margin: 0 0 $spacing-2;
  }
}

.register-link {
  font-size: $font-size-sm;
  font-weight: 600;
  color: $primary-600;
  text-decoration: none;
  
  &:hover {
    text-decoration: underline;
  }
}

.login-error,
.login-success {
  @include flex-start;
  align-items: center;
  gap: $spacing-2;
  padding: $spacing-3;
  border-radius: $border-radius-md;
  margin-top: $spacing-4;
  font-size: $font-size-sm;
}

.login-error {
  background-color: rgba($error-color, 0.1);
  border: 1px solid rgba($error-color, 0.2);
  color: $error-color;
}

.login-success {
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
