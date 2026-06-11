import { ref, computed, watch } from 'vue'
import { defineStore } from 'pinia'

export interface MenuItem {
  id: string
  name: string
  category: string
  price: number
  status: 'Available' | 'Out of Stock'
  isFavorite: boolean
}

export interface CartItem {
  menuItemId: string
  name: string
  price: number
  quantity: number
}

export interface Transaction {
  id: string
  items: CartItem[]
  total: number
  paymentMethod: 'cash' | 'qris'
  timestamp: string
  date: string
}

export interface DailyCash {
  date: string
  openingCash: number
  closingCash: number | null
  actualCash: number | null
}

function generateId(): string {
  return 'TXN-' + Date.now().toString(36).toUpperCase()
}

function getToday(): string {
  return new Date().toISOString().split('T')[0] as string
}

const TXN_STORAGE = 'admin-pos-transactions'
const CASH_STORAGE = 'admin-pos-cash'

function loadTransactions(): Transaction[] {
  try {
    const raw = localStorage.getItem(TXN_STORAGE)
    if (raw) return JSON.parse(raw) as Transaction[]
  } catch { /* ignore */ }
  return []
}

function saveTransactions(data: Transaction[]) {
  localStorage.setItem(TXN_STORAGE, JSON.stringify(data))
}

function loadDailyCash(): DailyCash[] {
  try {
    const raw = localStorage.getItem(CASH_STORAGE)
    if (raw) return JSON.parse(raw) as DailyCash[]
  } catch { /* ignore */ }
  return []
}

function saveDailyCash(data: DailyCash[]) {
  localStorage.setItem(CASH_STORAGE, JSON.stringify(data))
}

const defaultMenuItems: MenuItem[] = [
  { id: 'soto-lesah', name: 'Soto Lesah', category: 'Main Course', price: 25000, status: 'Available', isFavorite: true },
  { id: 'nasi-langgi', name: 'Nasi Langgi', category: 'Main Course', price: 20000, status: 'Available', isFavorite: true },
  { id: 'dawet-ireng', name: 'Dawet Ireng', category: 'Desserts', price: 10000, status: 'Available', isFavorite: true },
  { id: 'es-teh', name: 'Es Teh', category: 'Beverages', price: 5000, status: 'Available', isFavorite: false },
  { id: 'es-jeruk', name: 'Es Jeruk', category: 'Beverages', price: 7000, status: 'Available', isFavorite: false },
  { id: 'tempe-goreng', name: 'Tempe Goreng', category: 'Appetizers', price: 3000, status: 'Available', isFavorite: false },
  { id: 'tahu-goreng', name: 'Tahu Goreng', category: 'Appetizers', price: 3000, status: 'Available', isFavorite: false },
  { id: 'kerupuk', name: 'Kerupuk', category: 'Appetizers', price: 2000, status: 'Available', isFavorite: false },
]

export const usePosStore = defineStore('pos', () => {
  // Menu items
  const menuItems = ref<MenuItem[]>([...defaultMenuItems])

  // Cart state
  const cart = ref<CartItem[]>([])

  // Transactions
  const transactions = ref<Transaction[]>(loadTransactions())
  watch(transactions, saveTransactions, { deep: true })

  // Daily cash records
  const dailyCashRecords = ref<DailyCash[]>(loadDailyCash())
  watch(dailyCashRecords, saveDailyCash, { deep: true })

  // Computed getters
  const today = computed(() => getToday())

  const todayTransactions = computed(() =>
    transactions.value.filter((t) => t.date === today.value)
  )

  const todaySalesByItem = computed(() => {
    const map: Record<string, { name: string; quantity: number; revenue: number }> = {}
    for (const txn of todayTransactions.value) {
      for (const item of txn.items) {
        if (!map[item.menuItemId]) {
          map[item.menuItemId] = { name: item.name, quantity: 0, revenue: 0 }
        }
        map[item.menuItemId]!.quantity += item.quantity
        map[item.menuItemId]!.revenue += item.price * item.quantity
      }
    }
    return Object.values(map).sort((a, b) => b.quantity - a.quantity)
  })

  const todayRevenue = computed(() =>
    todayTransactions.value.reduce((sum, t) => sum + t.total, 0)
  )

  const todayCashRevenue = computed(() =>
    todayTransactions.value
      .filter((t) => t.paymentMethod === 'cash')
      .reduce((sum, t) => sum + t.total, 0)
  )

  const todayQrisRevenue = computed(() =>
    todayTransactions.value
      .filter((t) => t.paymentMethod === 'qris')
      .reduce((sum, t) => sum + t.total, 0)
  )

  const todayCashCount = computed(() =>
    todayTransactions.value.filter((t) => t.paymentMethod === 'cash').length
  )

  const todayQrisCount = computed(() =>
    todayTransactions.value.filter((t) => t.paymentMethod === 'qris').length
  )

  const todayCashRecord = computed(() => {
    return dailyCashRecords.value.find((d) => d.date === today.value) || null
  })

  const expectedClosingCash = computed(() => {
    const rec = todayCashRecord.value
    if (!rec) return 0
    return rec.openingCash + todayCashRevenue.value
  })

  const cashDifference = computed(() => {
    const rec = todayCashRecord.value
    if (!rec || rec.actualCash === null) return null
    return rec.actualCash - expectedClosingCash.value
  })

  // Actions
  function addToCart(menuItem: MenuItem) {
    const existing = cart.value.find((item) => item.menuItemId === menuItem.id)
    if (existing) {
      existing.quantity += 1
    } else {
      cart.value.push({
        menuItemId: menuItem.id,
        name: menuItem.name,
        price: menuItem.price,
        quantity: 1,
      })
    }
  }

  function updateCartQuantity(menuItemId: string, quantity: number) {
    const item = cart.value.find((i) => i.menuItemId === menuItemId)
    if (!item) return
    if (quantity <= 0) {
      cart.value = cart.value.filter((i) => i.menuItemId !== menuItemId)
    } else {
      item.quantity = quantity
    }
  }

  function removeFromCart(menuItemId: string) {
    cart.value = cart.value.filter((i) => i.menuItemId !== menuItemId)
  }

  function clearCart() {
    cart.value = []
  }

  function completeTransaction(paymentMethod: 'cash' | 'qris') {
    if (cart.value.length === 0) return
    const total = cart.value.reduce((sum, item) => sum + item.price * item.quantity, 0)
    const txn: Transaction = {
      id: generateId(),
      items: [...cart.value],
      total,
      paymentMethod,
      timestamp: new Date().toISOString(),
      date: getToday(),
    }
    transactions.value.push(txn)
    cart.value = []
  }

  function setOpeningCash(amount: number) {
    const todayStr = getToday()
    const existing = dailyCashRecords.value.find((d) => d.date === todayStr)
    if (existing) {
      existing.openingCash = amount
    } else {
      dailyCashRecords.value.push({
        date: todayStr,
        openingCash: amount,
        closingCash: null,
        actualCash: null,
      })
    }
  }

  function setActualCash(amount: number) {
    const todayStr = getToday()
    const existing = dailyCashRecords.value.find((d) => d.date === todayStr)
    if (existing) {
      existing.actualCash = amount
    } else {
      dailyCashRecords.value.push({
        date: todayStr,
        openingCash: 0,
        closingCash: null,
        actualCash: amount,
      })
    }
  }

  function closeDay(closingCash: number) {
    const todayStr = getToday()
    const existing = dailyCashRecords.value.find((d) => d.date === todayStr)
    if (existing) {
      existing.closingCash = closingCash
    }
  }

  // Best sellers helpers
  function getTransactionsForDateRange(startDate: string, endDate: string) {
    return transactions.value.filter((t) => t.date >= startDate && t.date <= endDate)
  }

  function getBestSellers(txns: Transaction[]) {
    const map: Record<string, { name: string; quantity: number; revenue: number }> = {}
    let totalQty = 0
    for (const txn of txns) {
      for (const item of txn.items) {
        if (!map[item.menuItemId]) {
          map[item.menuItemId] = { name: item.name, quantity: 0, revenue: 0 }
        }
        map[item.menuItemId]!.quantity += item.quantity
        map[item.menuItemId]!.revenue += item.price * item.quantity
        totalQty += item.quantity
      }
    }
    const sorted = Object.values(map).sort((a, b) => b.quantity - a.quantity)
    return sorted.map((item) => ({
      ...item,
      percentage: totalQty > 0 ? Math.round((item.quantity / totalQty) * 1000) / 10 : 0,
    }))
  }

  function getWeekStart(date: Date): Date {
    const d = new Date(date)
    const day = d.getDay()
    const diff = d.getDate() - day + (day === 0 ? -6 : 1)
    return new Date(d.setDate(diff))
  }

  function getWeekTransactions() {
    const now = new Date()
    const start = getWeekStart(now)
    const startStr = start.toISOString().split('T')[0] as string
    const endStr = now.toISOString().split('T')[0] as string
    return getTransactionsForDateRange(startStr, endStr)
  }

  function getMonthTransactions() {
    const now = new Date()
    const startStr = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-01`
    const endStr = now.toISOString().split('T')[0] as string
    return getTransactionsForDateRange(startStr, endStr)
  }

  return {
    menuItems,
    cart,
    transactions,
    dailyCashRecords,
    today,
    todayTransactions,
    todaySalesByItem,
    todayRevenue,
    todayCashRevenue,
    todayQrisRevenue,
    todayCashCount,
    todayQrisCount,
    todayCashRecord,
    expectedClosingCash,
    cashDifference,
    addToCart,
    updateCartQuantity,
    removeFromCart,
    clearCart,
    completeTransaction,
    setOpeningCash,
    setActualCash,
    closeDay,
    getBestSellers,
    getWeekTransactions,
    getMonthTransactions,
    todayTransactionsRaw: todayTransactions,
  }
})
