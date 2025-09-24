<template lang="pug">
.settings-page
  .settings-layout
    AppSidebar(
      :is-open="sidebarOpen"
      @toggle="toggleSidebar"
    )
    
    .settings-main
      AppHeader(
        @toggle-sidebar="toggleSidebar"
        @logout="handleLogout"
      )
      
      .settings-content
        .settings-header
          h1.settings-title 設定
          p.settings-subtitle アプリケーションの設定を管理します
        
        .settings-sections
          .settings-section
            .settings-section-header
              h2.settings-section-title 👤 プロフィール
              p.settings-section-description ユーザー情報を管理します
            
            .settings-section-content
              .profile-form
                .form-group
                  BaseInput(
                    v-model="profileForm.name"
                    label="お名前"
                    placeholder="山田太郎"
                    :error="profileErrors.name"
                  )
                
                .form-group
                  BaseInput(
                    v-model="profileForm.email"
                    type="email"
                    label="メールアドレス"
                    placeholder="your@email.com"
                    :error="profileErrors.email"
                  )
                
                .form-actions
                  BaseButton(
                    variant="primary"
                    :loading="profileLoading"
                    @click="updateProfile"
                  )
                    | プロフィールを更新
          
          .settings-section
            .settings-section-header
              h2.settings-section-title 🔒 パスワード変更
              p.settings-section-description セキュリティのため定期的にパスワードを変更してください
            
            .settings-section-content
              .password-form
                .form-group
                  BaseInput(
                    v-model="passwordForm.currentPassword"
                    type="password"
                    label="現在のパスワード"
                    placeholder="現在のパスワードを入力"
                    :error="passwordErrors.currentPassword"
                  )
                
                .form-group
                  BaseInput(
                    v-model="passwordForm.newPassword"
                    type="password"
                    label="新しいパスワード"
                    placeholder="新しいパスワードを入力"
                    :error="passwordErrors.newPassword"
                  )
                
                .form-group
                  BaseInput(
                    v-model="passwordForm.confirmPassword"
                    type="password"
                    label="パスワード確認"
                    placeholder="新しいパスワードを再入力"
                    :error="passwordErrors.confirmPassword"
                  )
                
                .form-actions
                  BaseButton(
                    variant="primary"
                    :loading="passwordLoading"
                    @click="updatePassword"
                  )
                    | パスワードを変更
          
          .settings-section
            .settings-section-header
              h2.settings-section-title ⚙️ アプリ設定
              p.settings-section-description アプリケーションの動作を設定します
            
            .settings-section-content
              .app-settings
                .setting-item
                  .setting-info
                    .setting-label テーマ
                    .setting-description 表示テーマを選択します
                  .setting-control
                    select.setting-select(v-model="appSettings.theme" @change="updateAppSettings")
                      option(value="light") ライト
                      option(value="dark") ダーク
                      option(value="auto") システム設定に従う
                
                .setting-item
                  .setting-info
                    .setting-label 言語
                    .setting-description 表示言語を選択します
                  .setting-control
                    select.setting-select(v-model="appSettings.language" @change="updateAppSettings")
                      option(value="ja") 日本語
                      option(value="en") English
                
                .setting-item
                  .setting-info
                    .setting-label 通知
                    .setting-description タスクの期限が近づいた時に通知します
                  .setting-control
                    .toggle-switch
                      input(
                        type="checkbox"
                        v-model="appSettings.notifications"
                        @change="updateAppSettings"
                      )
                      .toggle-slider
                
                .setting-item
                  .setting-info
                    .setting-label 自動保存
                    .setting-description タスクの変更を自動的に保存します
                  .setting-control
                    .toggle-switch
                      input(
                        type="checkbox"
                        v-model="appSettings.autoSave"
                        @change="updateAppSettings"
                      )
                      .toggle-slider
                
                .setting-item
                  .setting-info
                    .setting-label デフォルト表示
                    .setting-description タスクリストのデフォルト表示形式
                  .setting-control
                    select.setting-select(v-model="appSettings.defaultView" @change="updateAppSettings")
                      option(value="list") リスト表示
                      option(value="grid") グリッド表示
          
          .settings-section
            .settings-section-header
              h2.settings-section-title 📊 データ管理
              p.settings-section-description データのエクスポートやインポートを行います
            
            .settings-section-content
              .data-management
                .data-item
                  .data-info
                    .data-label データエクスポート
                    .data-description すべてのタスクデータをJSONファイルとしてダウンロードします
                  .data-control
                    BaseButton(
                      variant="secondary"
                      :loading="exportLoading"
                      @click="exportData"
                    )
                      | 📥 エクスポート
                
                .data-item
                  .data-info
                    .data-label データインポート
                    .data-description JSONファイルからタスクデータをインポートします
                  .data-control
                    input(
                      ref="importFileInput"
                      type="file"
                      accept=".json"
                      style="display: none"
                      @change="handleImportFile"
                    )
                    BaseButton(
                      variant="secondary"
                      :loading="importLoading"
                      @click="$refs.importFileInput.click()"
                    )
                      | 📤 インポート
                
                .data-item
                  .data-info
                    .data-label データ削除
                    .data-description すべてのタスクデータを削除します（復元不可）
                  .data-control
                    BaseButton(
                      variant="danger"
                      @click="confirmDataDeletion"
                    )
                      | 🗑️ すべて削除
          
          .settings-section
            .settings-section-header
              h2.settings-section-title ℹ️ アプリ情報
              p.settings-section-description アプリケーションの情報を表示します
            
            .settings-section-content
              .app-info
                .info-item
                  .info-label バージョン
                  .info-value v1.0.0
                
                .info-item
                  .info-label 最終更新
                  .info-value {{ lastUpdated }}
                
                .info-item
                  .info-label タスク数
                  .info-value {{ taskStats.total }}件
                
                .info-item
                  .info-label 完了タスク数
                  .info-value {{ taskStats.completed }}件
                
                .info-item
                  .info-label 完了率
                  .info-value {{ taskStats.completionRate }}%

  BaseModal(
    v-model="showDeleteConfirm"
    title="データ削除の確認"
    size="md"
  )
    .delete-confirm
      .delete-warning
        .warning-icon ⚠️
        .warning-text
          p この操作により、すべてのタスクデータが完全に削除されます。
          p.warning-emphasis この操作は取り消すことができません。
      
      .delete-input
        BaseInput(
          v-model="deleteConfirmText"
          label="確認のため「削除」と入力してください"
          placeholder="削除"
        )
      
      .delete-actions
        BaseButton(
          variant="ghost"
          @click="showDeleteConfirm = false"
        )
          | キャンセル
        
        BaseButton(
          variant="danger"
          :disabled="deleteConfirmText !== '削除'"
          :loading="deleteLoading"
          @click="deleteAllData"
        )
          | 完全に削除
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useTaskStore } from '@/stores/task'
import { showSuccessMessage, showErrorMessage, formatDate } from '@/utils/helpers'

import AppHeader from '@/components/layout/AppHeader.vue'
import AppSidebar from '@/components/layout/AppSidebar.vue'
import BaseInput from '@/components/common/BaseInput.vue'
import BaseButton from '@/components/common/BaseButton.vue'
import BaseModal from '@/components/common/BaseModal.vue'

const router = useRouter()
const authStore = useAuthStore()
const taskStore = useTaskStore()

// UI状態
const sidebarOpen = ref(false)

// プロフィール設定
const profileForm = ref({
  name: '',
  email: ''
})
const profileErrors = ref({
  name: '',
  email: ''
})
const profileLoading = ref(false)

// パスワード変更
const passwordForm = ref({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})
const passwordErrors = ref({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})
const passwordLoading = ref(false)

// アプリ設定
const appSettings = ref({
  theme: 'light',
  language: 'ja',
  notifications: true,
  autoSave: true,
  defaultView: 'list'
})

// データ管理
const exportLoading = ref(false)
const importLoading = ref(false)
const deleteLoading = ref(false)
const showDeleteConfirm = ref(false)
const deleteConfirmText = ref('')

// 計算プロパティ
const lastUpdated = computed(() => {
  return formatDate(new Date(), 'YYYY-MM-DD')
})

const taskStats = computed(() => {
  const tasks = taskStore.tasks
  const total = tasks.length
  const completed = tasks.filter(task => task.is_completed === 1).length
  const completionRate = total > 0 ? Math.round((completed / total) * 100) : 0
  
  return {
    total,
    completed,
    completionRate
  }
})

// メソッド
const toggleSidebar = () => {
  sidebarOpen.value = !sidebarOpen.value
}

const validateProfile = () => {
  profileErrors.value = {
    name: '',
    email: ''
  }
  
  if (!profileForm.value.name.trim()) {
    profileErrors.value.name = 'お名前は必須です'
  }
  
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!profileForm.value.email.trim()) {
    profileErrors.value.email = 'メールアドレスは必須です'
  } else if (!emailRegex.test(profileForm.value.email)) {
    profileErrors.value.email = '有効なメールアドレスを入力してください'
  }
  
  return !profileErrors.value.name && !profileErrors.value.email
}

const updateProfile = async () => {
  if (!validateProfile()) return
  
  profileLoading.value = true
  
  try {
    // プロフィール更新のAPI呼び出し（実装時に追加）
    await new Promise(resolve => setTimeout(resolve, 1000)) // 仮の遅延
    
    showSuccessMessage('プロフィールを更新しました')
  } catch (error) {
    console.error('Profile update error:', error)
    showErrorMessage('プロフィールの更新に失敗しました')
  } finally {
    profileLoading.value = false
  }
}

const validatePassword = () => {
  passwordErrors.value = {
    currentPassword: '',
    newPassword: '',
    confirmPassword: ''
  }
  
  if (!passwordForm.value.currentPassword) {
    passwordErrors.value.currentPassword = '現在のパスワードは必須です'
  }
  
  if (!passwordForm.value.newPassword) {
    passwordErrors.value.newPassword = '新しいパスワードは必須です'
  } else if (passwordForm.value.newPassword.length < 8) {
    passwordErrors.value.newPassword = 'パスワードは8文字以上で入力してください'
  }
  
  if (passwordForm.value.newPassword !== passwordForm.value.confirmPassword) {
    passwordErrors.value.confirmPassword = 'パスワードが一致しません'
  }
  
  return !passwordErrors.value.currentPassword && 
         !passwordErrors.value.newPassword && 
         !passwordErrors.value.confirmPassword
}

const updatePassword = async () => {
  if (!validatePassword()) return
  
  passwordLoading.value = true
  
  try {
    // パスワード更新のAPI呼び出し（実装時に追加）
    await new Promise(resolve => setTimeout(resolve, 1000)) // 仮の遅延
    
    // フォームをリセット
    passwordForm.value = {
      currentPassword: '',
      newPassword: '',
      confirmPassword: ''
    }
    
    showSuccessMessage('パスワードを変更しました')
  } catch (error) {
    console.error('Password update error:', error)
    showErrorMessage('パスワードの変更に失敗しました')
  } finally {
    passwordLoading.value = false
  }
}

const updateAppSettings = () => {
  // ローカルストレージに設定を保存
  localStorage.setItem('appSettings', JSON.stringify(appSettings.value))
  showSuccessMessage('設定を保存しました')
}

const exportData = async () => {
  exportLoading.value = true
  
  try {
    const data = {
      tasks: taskStore.tasks,
      exportDate: new Date().toISOString(),
      version: '1.0.0'
    }
    
    const blob = new Blob([JSON.stringify(data, null, 2)], {
      type: 'application/json'
    })
    
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `todoapp-export-${formatDate(new Date(), 'YYYY-MM-DD')}.json`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
    
    showSuccessMessage('データをエクスポートしました')
  } catch (error) {
    console.error('Export error:', error)
    showErrorMessage('エクスポートに失敗しました')
  } finally {
    exportLoading.value = false
  }
}

const handleImportFile = async (event) => {
  const file = event.target.files[0]
  if (!file) return
  
  importLoading.value = true
  
  try {
    const text = await file.text()
    const data = JSON.parse(text)
    
    if (!data.tasks || !Array.isArray(data.tasks)) {
      throw new Error('Invalid file format')
    }
    
    // インポート処理（実装時に追加）
    await new Promise(resolve => setTimeout(resolve, 1000)) // 仮の遅延
    
    showSuccessMessage(`${data.tasks.length}件のタスクをインポートしました`)
    
    // ファイル入力をリセット
    event.target.value = ''
  } catch (error) {
    console.error('Import error:', error)
    showErrorMessage('インポートに失敗しました。ファイル形式を確認してください')
  } finally {
    importLoading.value = false
  }
}

const confirmDataDeletion = () => {
  deleteConfirmText.value = ''
  showDeleteConfirm.value = true
}

const deleteAllData = async () => {
  deleteLoading.value = true
  
  try {
    // 全データ削除のAPI呼び出し（実装時に追加）
    await new Promise(resolve => setTimeout(resolve, 1000)) // 仮の遅延
    
    showDeleteConfirm.value = false
    deleteConfirmText.value = ''
    
    showSuccessMessage('すべてのデータを削除しました')
  } catch (error) {
    console.error('Delete error:', error)
    showErrorMessage('データの削除に失敗しました')
  } finally {
    deleteLoading.value = false
  }
}

const handleLogout = async () => {
  try {
    await authStore.logout()
    showSuccessMessage('ログアウトしました')
    router.push('/login?message=logout')
  } catch (error) {
    console.error('Logout error:', error)
    showErrorMessage('ログアウトに失敗しました')
  }
}

// ライフサイクル
onMounted(() => {
  // ユーザー情報を設定
  if (authStore.user) {
    profileForm.value = {
      name: authStore.user.name || '',
      email: authStore.user.email || ''
    }
  }
  
  // 保存された設定を読み込み
  const savedSettings = localStorage.getItem('appSettings')
  if (savedSettings) {
    try {
      appSettings.value = { ...appSettings.value, ...JSON.parse(savedSettings) }
    } catch (error) {
      console.error('Failed to load settings:', error)
    }
  }
})
</script>

<style lang="scss" scoped>
.settings-page {
  min-height: 100vh;
  background-color: $gray-50;
}

.settings-layout {
  @include flex-start;
  min-height: 100vh;
}

.settings-main {
  flex: 1;
  min-width: 0;
}

.settings-content {
  padding: $spacing-6;
  max-width: 800px;
  
  @include mobile {
    padding: $spacing-4;
  }
}

.settings-header {
  margin-bottom: $spacing-8;
  
  .settings-title {
    font-size: $font-size-2xl;
    font-weight: 700;
    color: $gray-900;
    margin: 0 0 $spacing-2;
  }
  
  .settings-subtitle {
    font-size: $font-size-base;
    color: $gray-600;
    margin: 0;
  }
}

.settings-sections {
  display: grid;
  gap: $spacing-8;
}

.settings-section {
  background: white;
  border-radius: $border-radius-lg;
  box-shadow: $shadow-sm;
  overflow: hidden;
}

.settings-section-header {
  padding: $spacing-6;
  border-bottom: 1px solid $gray-200;
  
  .settings-section-title {
    font-size: $font-size-lg;
    font-weight: 600;
    color: $gray-900;
    margin: 0 0 $spacing-1;
  }
  
  .settings-section-description {
    font-size: $font-size-sm;
    color: $gray-600;
    margin: 0;
  }
}

.settings-section-content {
  padding: $spacing-6;
}

.profile-form,
.password-form {
  .form-group {
    margin-bottom: $spacing-5;
  }
  
  .form-actions {
    margin-top: $spacing-6;
  }
}

.app-settings {
  display: grid;
  gap: $spacing-6;
}

.setting-item {
  @include flex-between;
  align-items: flex-start;
  gap: $spacing-4;
  
  @include mobile {
    flex-direction: column;
    align-items: stretch;
  }
}

.setting-info {
  flex: 1;
  
  .setting-label {
    font-size: $font-size-base;
    font-weight: 500;
    color: $gray-900;
    margin-bottom: $spacing-1;
  }
  
  .setting-description {
    font-size: $font-size-sm;
    color: $gray-600;
  }
}

.setting-control {
  flex-shrink: 0;
}

.setting-select {
  padding: $spacing-2 $spacing-3;
  border: 1px solid $gray-300;
  border-radius: $border-radius-md;
  font-size: $font-size-sm;
  background: white;
  min-width: 150px;
  
  &:focus {
    outline: none;
    border-color: $primary-500;
    box-shadow: 0 0 0 3px rgba($primary-500, 0.1);
  }
}

.toggle-switch {
  position: relative;
  width: 48px;
  height: 24px;
  
  input {
    opacity: 0;
    width: 0;
    height: 0;
    
    &:checked + .toggle-slider {
      background-color: $primary-600;
      
      &::before {
        transform: translateX(24px);
      }
    }
  }
}

.toggle-slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: $gray-300;
  border-radius: 24px;
  transition: all $transition-base;
  
  &::before {
    position: absolute;
    content: '';
    height: 20px;
    width: 20px;
    left: 2px;
    bottom: 2px;
    background-color: white;
    border-radius: 50%;
    transition: all $transition-base;
  }
}

.data-management {
  display: grid;
  gap: $spacing-6;
}

.data-item {
  @include flex-between;
  align-items: flex-start;
  gap: $spacing-4;
  
  @include mobile {
    flex-direction: column;
    align-items: stretch;
  }
}

.data-info {
  flex: 1;
  
  .data-label {
    font-size: $font-size-base;
    font-weight: 500;
    color: $gray-900;
    margin-bottom: $spacing-1;
  }
  
  .data-description {
    font-size: $font-size-sm;
    color: $gray-600;
  }
}

.data-control {
  flex-shrink: 0;
}

.app-info {
  display: grid;
  gap: $spacing-4;
}

.info-item {
  @include flex-between;
  align-items: center;
  padding: $spacing-3 0;
  border-bottom: 1px solid $gray-100;
  
  &:last-child {
    border-bottom: none;
  }
}

.info-label {
  font-size: $font-size-sm;
  font-weight: 500;
  color: $gray-700;
}

.info-value {
  font-size: $font-size-sm;
  color: $gray-900;
}

.delete-confirm {
  .delete-warning {
    @include flex-start;
    gap: $spacing-3;
    margin-bottom: $spacing-6;
    padding: $spacing-4;
    background-color: rgba($error-color, 0.1);
    border: 1px solid rgba($error-color, 0.2);
    border-radius: $border-radius-md;
    
    .warning-icon {
      font-size: $font-size-xl;
      color: $error-color;
      flex-shrink: 0;
    }
    
    .warning-text {
      color: $error-color;
      
      p {
        margin: 0 0 $spacing-2;
        
        &:last-child {
          margin-bottom: 0;
        }
      }
      
      .warning-emphasis {
        font-weight: 600;
      }
    }
  }
  
  .delete-input {
    margin-bottom: $spacing-6;
  }
  
  .delete-actions {
    @include flex-end;
    gap: $spacing-3;
  }
}
</style>
