export interface User {
  id: number
  name: string
  email: string
  created_at: string
  updated_at: string
}

export interface Category {
  id: number
  name: string
  menu_items?: MenuItem[]
}

export interface MenuItem {
  id: number
  name: string
  category_id: number
  category?: Category
  price: number
  image?: string
  status: 'Available' | 'Out of Stock'
  is_favorite: boolean
}

export interface TransactionItem {
  id: number
  transaction_id: number
  menu_item_id: number
  menu_item?: MenuItem
  name: string
  price: number
  quantity: number
}

export interface Transaction {
  id: number
  transaction_id: string
  total: number
  payment_method: 'cash' | 'qris' | ''
  status: 'waiting' | 'completed'
  table_id?: number | null
  table?: Table | null
  table_number: string
  customer_name: string
  items: TransactionItem[]
  timestamp: string
  date: string
}

export interface Table {
  id: number
  table_id: string
  seats: number
  status: 'Free' | 'Occupied' | 'Reserved'
  order_id?: string | null
}

export interface CashRecord {
  id: number
  date: string
  opening_cash: number
  closing_cash?: number | null
  actual_cash?: number | null
  expenses?: string
}

export interface ExpenseItem {
  description: string
  amount: number
}

export interface Setting {
  id: number
  key: string
  value: string
}

export interface DashboardStats {
  today_revenue: number
  cash_count: number
  cash_revenue: number
  qris_count: number
  qris_revenue: number
  total_orders: number
}

export interface SalesByItem {
  name: string
  quantity: number
  revenue: number
}

export interface BestSellerItem {
  id: number
  name: string
  category_id: number
  category_name: string
  quantity: number
  revenue: number
  percentage: number
}

export interface PaymentBreakdown {
  cash: {
    revenue: number
    transactions: number
  }
  qris: {
    revenue: number
    transactions: number
  }
}

export interface ApiResponse<T> {
  success: boolean
  message?: string
  data?: T
}

export interface AuthResponse {
  token: string
  user: User
}

export interface DailyReportSummary {
  total_sales: number
  total_cash_sales: number
  total_qris_sales: number
  total_expenses: number
  net_income: number
  transaction_count: number
}

export interface DailyReport {
  date: string
  transactions: Transaction[]
  cash_record: CashRecord | null
  expenses: ExpenseItem[]
  summary: DailyReportSummary
}
