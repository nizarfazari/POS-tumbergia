import { api } from './client'
import type { DashboardStats, SalesByItem, BestSellerItem, PaymentBreakdown, DailyReport } from '../types/api'

export const reportApi = {
  async dashboardStats(signal?: AbortSignal): Promise<DashboardStats> {
    return api.get<DashboardStats>('/reports/dashboard', signal)
  },

  async todaySales(signal?: AbortSignal): Promise<SalesByItem[]> {
    return api.get<SalesByItem[]>('/reports/sales', signal)
  },

  async bestSellers(period: 'today' | 'week' | 'month', categoryId?: number, signal?: AbortSignal): Promise<BestSellerItem[]> {
    let url = `/reports/best-sellers?period=${period}`
    if (categoryId) url += `&category_id=${categoryId}`
    return api.get<BestSellerItem[]>(url, signal)
  },

  async paymentBreakdown(period: 'today' | 'week' | 'month', signal?: AbortSignal): Promise<PaymentBreakdown> {
    return api.get<PaymentBreakdown>(`/reports/payment-breakdown?period=${period}`, signal)
  },

  async dailyReport(date: string, signal?: AbortSignal): Promise<DailyReport> {
    return api.get<DailyReport>(`/reports/daily?date=${date}`, signal)
  },
}
