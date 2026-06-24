import { api } from './client'
import type { DashboardStats, SalesByItem, BestSellerItem, PaymentBreakdown } from '../types/api'

export const reportApi = {
  async dashboardStats(signal?: AbortSignal): Promise<DashboardStats> {
    return api.get<DashboardStats>('/reports/dashboard', signal)
  },

  async todaySales(signal?: AbortSignal): Promise<SalesByItem[]> {
    return api.get<SalesByItem[]>('/reports/sales', signal)
  },

  async bestSellers(period: 'today' | 'week' | 'month', signal?: AbortSignal): Promise<BestSellerItem[]> {
    return api.get<BestSellerItem[]>(`/reports/best-sellers?period=${period}`, signal)
  },

  async paymentBreakdown(period: 'today' | 'week' | 'month', signal?: AbortSignal): Promise<PaymentBreakdown> {
    return api.get<PaymentBreakdown>(`/reports/payment-breakdown?period=${period}`, signal)
  },
}
