import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { menuApi, categoryApi } from '../api/menu'
import { transactionApi } from '../api/transaction'
import { cashApi } from '../api/cash'
import { reportApi } from '../api/report'
import type { MenuItem, Transaction, CashRecord, DashboardStats, SalesByItem, BestSellerItem, PaymentBreakdown } from '../types/api'
import type { CreateMenuItemRequest } from '../api/menu'

export interface CartItem {
  menuItemId: number
  name: string
  price: number
  quantity: number
}

function getToday(): string {
  return new Date().toISOString().split('T')[0] as string
}

export const usePosStore = defineStore('pos', () => {
  // Menu items
  const menuItems = ref<MenuItem[]>([])
  const isLoadingMenu = ref(false)

  // Categories
  const categories = ref<import('../types/api').Category[]>([])
  const isLoadingCategories = ref(false)

  // Cart state
  const cart = ref<CartItem[]>([])

  // Transactions
  const transactions = ref<Transaction[]>([])
  const isLoadingTransactions = ref(false)

  // Daily cash records
  const cashRecords = ref<CashRecord[]>([])
  const isLoadingCash = ref(false)

  // Dashboard stats
  const dashboardStats = ref<DashboardStats | null>(null)
  const isLoadingStats = ref(false)

  // Computed getters
  const today = computed(() => getToday())

  const todayTransactions = computed(() =>
    transactions.value.filter((t) => t.date === today.value)
  )

  const todaySalesByItem = computed<SalesByItem[]>(() => {
    const map: Record<string, SalesByItem> = {}
    for (const txn of todayTransactions.value) {
      for (const item of txn.items) {
        let entry = map[item.name]
        if (!entry) {
          entry = { name: item.name, quantity: 0, revenue: 0 }
          map[item.name] = entry
        }
        entry.quantity += item.quantity
        entry.revenue += item.price * item.quantity
      }
    }
    return Object.values(map).sort((a, b) => b.quantity - a.quantity)
  })

  const todayRevenue = computed(() =>
    todayTransactions.value.reduce((sum, t) => sum + t.total, 0)
  )

  const todayCashRevenue = computed(() =>
    todayTransactions.value
      .filter((t) => t.payment_method === 'cash')
      .reduce((sum, t) => sum + t.total, 0)
  )

  const todayQrisRevenue = computed(() =>
    todayTransactions.value
      .filter((t) => t.payment_method === 'qris')
      .reduce((sum, t) => sum + t.total, 0)
  )

  const todayCashCount = computed(() =>
    todayTransactions.value.filter((t) => t.payment_method === 'cash').length
  )

  const todayQrisCount = computed(() =>
    todayTransactions.value.filter((t) => t.payment_method === 'qris').length
  )

  const todayCashRecord = computed(() => {
    return cashRecords.value.find((d) => d.date === today.value) || null
  })

  const todayExpenses = computed(() => {
    const rec = todayCashRecord.value
    if (!rec || !rec.expenses) return 0
    try {
      const items = JSON.parse(rec.expenses)
      if (Array.isArray(items)) {
        return items.reduce((sum: number, i: { amount: number }) => sum + (i.amount || 0), 0)
      }
    } catch {}
    return 0
  })

  const expectedClosingCash = computed(() => {
    const rec = todayCashRecord.value
    if (!rec) return 0
    return rec.opening_cash + todayCashRevenue.value - todayExpenses.value
  })

  const cashDifference = computed(() => {
    const rec = todayCashRecord.value
    if (!rec || rec.actual_cash === null || rec.actual_cash === undefined) return null
    return rec.actual_cash - expectedClosingCash.value
  })

  // API Actions
  async function loadMenu(signal?: AbortSignal) {
    isLoadingMenu.value = true
    try {
      menuItems.value = await menuApi.getAll(signal)
    } catch (err) {
      console.error('Failed to load menu:', err)
    } finally {
      isLoadingMenu.value = false
    }
  }

  async function loadCategories(signal?: AbortSignal) {
    isLoadingCategories.value = true
    try {
      categories.value = await categoryApi.getAll(signal)
    } catch (err) {
      console.error('Failed to load categories:', err)
    } finally {
      isLoadingCategories.value = false
    }
  }

  async function createCategory(name: string) {
    const category = await categoryApi.create(name)
    await loadCategories()
    return category
  }

  async function deleteCategory(id: number) {
    await categoryApi.delete(id)
    await loadCategories()
  }

  async function updateCategory(id: number, name: string) {
    const category = await categoryApi.update(id, name)
    await loadCategories()
    return category
  }

  async function createMenuItem(data: CreateMenuItemRequest) {
    const item = await menuApi.create(data)
    await loadMenu()
    return item
  }

  async function updateMenuItem(id: number, data: import('../api/menu').UpdateMenuItemRequest) {
    const item = await menuApi.update(id, data)
    await loadMenu()
    return item
  }

  async function deleteMenuItem(id: number) {
    await menuApi.delete(id)
    await loadMenu()
  }

  async function loadTransactions(signal?: AbortSignal) {
    isLoadingTransactions.value = true
    try {
      transactions.value = await transactionApi.getAll(undefined, signal)
    } catch (err) {
      console.error('Failed to load transactions:', err)
    } finally {
      isLoadingTransactions.value = false
    }
  }

  async function loadDashboardStats(signal?: AbortSignal) {
    isLoadingStats.value = true
    try {
      dashboardStats.value = await reportApi.dashboardStats(signal)
    } catch (err) {
      console.error('Failed to load dashboard stats:', err)
    } finally {
      isLoadingStats.value = false
    }
  }

  async function loadTodaySales(signal?: AbortSignal) {
    try {
      return await reportApi.todaySales(signal)
    } catch (err) {
      console.error('Failed to load today sales:', err)
      return []
    }
  }

  async function loadBestSellers(period: 'today' | 'week' | 'month', categoryId?: number, signal?: AbortSignal): Promise<BestSellerItem[]> {
    try {
      return await reportApi.bestSellers(period, categoryId, signal)
    } catch (err) {
      console.error('Failed to load best sellers:', err)
      return []
    }
  }

  async function loadPaymentBreakdown(period: 'today' | 'week' | 'month', signal?: AbortSignal): Promise<PaymentBreakdown | null> {
    try {
      return await reportApi.paymentBreakdown(period, signal)
    } catch (err) {
      console.error('Failed to load payment breakdown:', err)
      return null
    }
  }

  async function loadCashRecords(signal?: AbortSignal) {
    isLoadingCash.value = true
    try {
      const record = await cashApi.getToday(signal)
      cashRecords.value = [record]
    } catch {
      // No cash record for today is normal
      cashRecords.value = []
    } finally {
      isLoadingCash.value = false
    }
  }

  async function loadAllData(signal?: AbortSignal) {
    await Promise.all([
      loadMenu(signal),
      loadTransactions(signal),
      loadDashboardStats(signal),
      loadCashRecords(signal),
    ])
  }

  // Cart Actions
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

  function updateCartQuantity(menuItemId: number, quantity: number) {
    const item = cart.value.find((i) => i.menuItemId === menuItemId)
    if (!item) return
    if (quantity <= 0) {
      cart.value = cart.value.filter((i) => i.menuItemId !== menuItemId)
    } else {
      item.quantity = quantity
    }
  }

  function removeFromCart(menuItemId: number) {
    cart.value = cart.value.filter((i) => i.menuItemId !== menuItemId)
  }

  function clearCart() {
    cart.value = []
  }

  async function completeTransaction(paymentMethod: 'cash' | 'qris' | undefined, tableNumber: string, customerName?: string, tableId?: number) {
    if (cart.value.length === 0) return
    const items = cart.value.map((item) => ({
      menu_item_id: item.menuItemId,
      quantity: item.quantity,
    }))
    const txn = await transactionApi.create({
      items,
      payment_method: paymentMethod,
      table_number: tableNumber,
      table_id: tableId,
      customer_name: customerName || undefined,
    })
    transactions.value.unshift(txn)
    cart.value = []
    // Refresh stats
    await loadDashboardStats()
    await loadCashRecords()
  }

  async function setOpeningCash(amount: number) {
    const record = await cashApi.setOpening(amount)
    const idx = cashRecords.value.findIndex((r) => r.date === record.date)
    if (idx >= 0) {
      cashRecords.value[idx] = record
    } else {
      cashRecords.value.push(record)
    }
  }

  async function setActualCash(amount: number) {
    const record = await cashApi.setActual(amount)
    const idx = cashRecords.value.findIndex((r) => r.date === record.date)
    if (idx >= 0) {
      cashRecords.value[idx] = record
    } else {
      cashRecords.value.push(record)
    }
  }

  async function addExpense(description: string, amount: number) {
    const record = await cashApi.addExpense(description, amount)
    const idx = cashRecords.value.findIndex((r) => r.date === record.date)
    if (idx >= 0) {
      cashRecords.value[idx] = record
    } else {
      cashRecords.value.push(record)
    }
    return record
  }

  async function closeDay(closingCash: number) {
    const record = await cashApi.closeDay(closingCash)
    const idx = cashRecords.value.findIndex((r) => r.date === record.date)
    if (idx >= 0) {
      cashRecords.value[idx] = record
    } else {
      cashRecords.value.push(record)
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
        let entry = map[item.name]
        if (!entry) {
          entry = { name: item.name, quantity: 0, revenue: 0 }
          map[item.name] = entry
        }
        entry.quantity += item.quantity
        entry.revenue += item.price * item.quantity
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
    cashRecords,
    dashboardStats,
    categories,
    isLoadingMenu,
    isLoadingTransactions,
    isLoadingCash,
    isLoadingStats,
    isLoadingCategories,
    today,
    todayTransactions,
    todaySalesByItem,
    todayRevenue,
    todayCashRevenue,
    todayQrisRevenue,
    todayCashCount,
    todayQrisCount,
    todayCashRecord,
    todayExpenses,
    expectedClosingCash,
    cashDifference,
    addToCart,
    updateCartQuantity,
    removeFromCart,
    clearCart,
    completeTransaction,
    setOpeningCash,
    setActualCash,
    addExpense,
    closeDay,
    getBestSellers,
    getWeekTransactions,
    getMonthTransactions,
    loadMenu,
    loadCategories,
    createCategory,
    updateCategory,
    deleteCategory,
    createMenuItem,
    updateMenuItem,
    deleteMenuItem,
    loadTransactions,
    loadDashboardStats,
    loadTodaySales,
    loadBestSellers,
    loadPaymentBreakdown,
    loadCashRecords,
    loadAllData,
    todayTransactionsRaw: todayTransactions,
  }
})
