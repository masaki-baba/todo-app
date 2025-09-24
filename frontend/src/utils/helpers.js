// 日付フォーマット関数
export const formatDate = (date, format = 'YYYY-MM-DD') => {
  if (!date) return ''
  
  const d = new Date(date)
  const year = d.getFullYear()
  const month = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const hours = String(d.getHours()).padStart(2, '0')
  const minutes = String(d.getMinutes()).padStart(2, '0')
  
  switch (format) {
    case 'YYYY-MM-DD':
      return `${year}-${month}-${day}`
    case 'YYYY/MM/DD':
      return `${year}/${month}/${day}`
    case 'MM/DD':
      return `${month}/${day}`
    case 'YYYY-MM-DD HH:mm':
      return `${year}-${month}-${day} ${hours}:${minutes}`
    case 'relative':
      return getRelativeTime(d)
    default:
      return d.toLocaleDateString('ja-JP')
  }
}

// 相対時間の取得
export const getRelativeTime = (date) => {
  if (!date) return ''
  
  const now = new Date()
  const target = new Date(date)
  const diffMs = target.getTime() - now.getTime()
  const diffDays = Math.ceil(diffMs / (1000 * 60 * 60 * 24))
  
  if (diffDays === 0) {
    return '今日'
  } else if (diffDays === 1) {
    return '明日'
  } else if (diffDays === -1) {
    return '昨日'
  } else if (diffDays > 1 && diffDays <= 7) {
    return `${diffDays}日後`
  } else if (diffDays < -1 && diffDays >= -7) {
    return `${Math.abs(diffDays)}日前`
  } else if (diffDays > 7) {
    return formatDate(date, 'MM/DD')
  } else {
    return formatDate(date, 'MM/DD')
  }
}

// 期限の状態を取得
export const getDueDateStatus = (dueDate, isCompleted = false) => {
  if (!dueDate || isCompleted) return 'none'
  
  const now = new Date()
  const due = new Date(dueDate)
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const dueDay = new Date(due.getFullYear(), due.getMonth(), due.getDate())
  
  const diffMs = dueDay.getTime() - today.getTime()
  const diffDays = diffMs / (1000 * 60 * 60 * 24)
  
  if (diffDays < 0) {
    return 'overdue'
  } else if (diffDays === 0) {
    return 'today'
  } else if (diffDays <= 3) {
    return 'upcoming'
  } else {
    return 'future'
  }
}

// タスクの優先度色を取得
export const getPriorityColor = (priority) => {
  switch (priority) {
    case 'high':
      return '#ef4444'
    case 'medium':
      return '#f59e0b'
    case 'low':
      return '#10b981'
    default:
      return '#6b7280'
  }
}

// 文字列の切り詰め
export const truncateText = (text, maxLength = 100) => {
  if (!text || text.length <= maxLength) return text
  return text.substring(0, maxLength) + '...'
}

// デバウンス関数
export const debounce = (func, wait) => {
  let timeout
  return function executedFunction(...args) {
    const later = () => {
      clearTimeout(timeout)
      func(...args)
    }
    clearTimeout(timeout)
    timeout = setTimeout(later, wait)
  }
}

// スロットル関数
export const throttle = (func, limit) => {
  let inThrottle
  return function(...args) {
    if (!inThrottle) {
      func.apply(this, args)
      inThrottle = true
      setTimeout(() => inThrottle = false, limit)
    }
  }
}

// ローカルストレージのヘルパー
export const storage = {
  get(key, defaultValue = null) {
    try {
      const item = localStorage.getItem(key)
      return item ? JSON.parse(item) : defaultValue
    } catch (error) {
      console.error('Error reading from localStorage:', error)
      return defaultValue
    }
  },
  
  set(key, value) {
    try {
      localStorage.setItem(key, JSON.stringify(value))
      return true
    } catch (error) {
      console.error('Error writing to localStorage:', error)
      return false
    }
  },
  
  remove(key) {
    try {
      localStorage.removeItem(key)
      return true
    } catch (error) {
      console.error('Error removing from localStorage:', error)
      return false
    }
  }
}

// バリデーション関数
export const validators = {
  email(email) {
    const re = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
    return re.test(email)
  },
  
  password(password) {
    return password && password.length >= 6
  },
  
  required(value) {
    return value !== null && value !== undefined && value !== ''
  },
  
  minLength(value, min) {
    return value && value.length >= min
  },
  
  maxLength(value, max) {
    return !value || value.length <= max
  }
}

// エラーメッセージの生成
export const getErrorMessage = (error) => {
  if (typeof error === 'string') return error
  if (error?.message) return error.message
  if (error?.response?.data?.error) return error.response.data.error
  if (error?.response?.data?.message) return error.response.data.message
  return 'エラーが発生しました'
}

// 成功メッセージの表示時間
export const TOAST_DURATION = {
  SHORT: 2000,
  MEDIUM: 3000,
  LONG: 5000
}

// キーボードショートカットのヘルパー
export const isKeyCombo = (event, combo) => {
  const keys = combo.toLowerCase().split('+')
  const modifiers = {
    ctrl: event.ctrlKey || event.metaKey,
    shift: event.shiftKey,
    alt: event.altKey
  }
  
  let hasAllModifiers = true
  let keyPressed = false
  
  keys.forEach(key => {
    if (key === 'ctrl' || key === 'cmd') {
      if (!modifiers.ctrl) hasAllModifiers = false
    } else if (key === 'shift') {
      if (!modifiers.shift) hasAllModifiers = false
    } else if (key === 'alt') {
      if (!modifiers.alt) hasAllModifiers = false
    } else {
      if (event.key.toLowerCase() === key) {
        keyPressed = true
      }
    }
  })
  
  return hasAllModifiers && keyPressed
}

// ファイルサイズのフォーマット
export const formatFileSize = (bytes) => {
  if (bytes === 0) return '0 Bytes'
  
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// カラーユーティリティ
export const hexToRgba = (hex, alpha = 1) => {
  const r = parseInt(hex.slice(1, 3), 16)
  const g = parseInt(hex.slice(3, 5), 16)
  const b = parseInt(hex.slice(5, 7), 16)
  
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
}
