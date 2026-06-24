<script setup lang="ts">
import { RouterView, useRoute } from 'vue-router'
import { ref, h, type VNode, computed } from 'vue'
import PageNavbar from './components/PageNavbar.vue'

const route = useRoute()
const isMobileMenuOpen = ref(false)

const showSidebar = computed(() => !route.meta.hideSidebar)

function svgIcon(
  className: string | undefined,
  children: VNode[]
): VNode {
  return h(
    'svg',
    {
      xmlns: 'http://www.w3.org/2000/svg',
      width: '24',
      height: '24',
      viewBox: '0 0 24 24',
      fill: 'none',
      stroke: 'currentColor',
      'stroke-width': '2',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      class: className,
    },
    children
  )
}

function DashboardIcon(props: { class?: string }) {
  return svgIcon(props.class, [
    h('rect', { width: 7, height: 9, x: 3, y: 3, rx: 1 }),
    h('rect', { width: 7, height: 5, x: 14, y: 3, rx: 1 }),
    h('rect', { width: 7, height: 9, x: 14, y: 12, rx: 1 }),
    h('rect', { width: 7, height: 5, x: 3, y: 16, rx: 1 }),
  ])
}

function MenuIcon(props: { class?: string }) {
  return svgIcon(props.class, [
    h('path', { d: 'M3 7h18' }),
    h('path', { d: 'M3 12h18' }),
    h('path', { d: 'M3 17h18' }),
  ])
}

function CashierIcon(props: { class?: string }) {
  return svgIcon(props.class, [
    h('path', { d: 'M6 2 3 6v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6l-3-4Z' }),
    h('path', { d: 'M3 6h18' }),
    h('path', { d: 'M16 10a4 4 0 0 1-8 0' }),
  ])
}

function OrderIcon(props: { class?: string }) {
  return svgIcon(props.class, [
    h('path', { d: 'M9 5H7a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-2' }),
    h('rect', { width: 6, height: 4, x: 9, y: 3, rx: 2 }),
    h('path', { d: 'M9 14h.01' }),
    h('path', { d: 'M12 14h.01' }),
    h('path', { d: 'M15 14h.01' }),
    h('path', { d: 'M9 17h.01' }),
    h('path', { d: 'M12 17h.01' }),
    h('path', { d: 'M15 17h.01' }),
  ])
}

function ReportsIcon(props: { class?: string }) {
  return svgIcon(props.class, [
    h('path', { d: 'M3 3v18h18' }),
    h('path', { d: 'm19 9-5 5-4-4-3 3' }),
  ])
}

function TableIcon(props: { class?: string }) {
  return svgIcon(props.class, [
    h('path', { d: 'M12 3v18' }),
    h('path', { d: 'M3 7h18' }),
    h('path', { d: 'M3 12h18' }),
    h('path', { d: 'M3 17h18' }),
    h('path', { d: 'M3 3h18v18H3z' }),
  ])
}

function AccountingIcon(props: { class?: string }) {
  return svgIcon(props.class, [
    h('path', { d: 'M21 12V7H5a2 2 0 0 1 0-4h14v4' }),
    h('path', { d: 'M3 5v14a2 2 0 0 0 2 2h16v-4' }),
    h('path', { d: 'M18 12a2 2 0 0 0 0 4h4v-4Z' }),
  ])
}

function CategoriesIcon(props: { class?: string }) {
  return svgIcon(props.class, [
    h('path', { d: 'M3 7v14a2 2 0 0 0 2 2h14' }),
    h('path', { d: 'M6 2h12a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2z' }),
    h('path', { d: 'M12 2v16' }),
  ])
}

function SettingsIcon(props: { class?: string }) {
  return svgIcon(props.class, [
    h('path', {
      d: 'M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.1a2 2 0 0 1-1-1.72v-.51a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z',
    }),
    h('circle', { cx: '12', cy: '12', r: '3' }),
  ])
}

const navItems = [
  { name: 'Dashboard', path: '/dashboard', icon: DashboardIcon },
  { name: 'Menu', path: '/menu', icon: MenuIcon },
  { name: 'Cashier', path: '/cashier', icon: CashierIcon },
  { name: 'Orders', path: '/orders', icon: OrderIcon },
  { name: 'Reports', path: '/reports', icon: ReportsIcon },
  { name: 'Tables', path: '/tables', icon: TableIcon },
  { name: 'Accounting', path: '/accounting', icon: AccountingIcon },
  { name: 'Categories', path: '/categories', icon: CategoriesIcon },
  { name: 'Settings', path: '/settings', icon: SettingsIcon },
]

const isActive = (path: string) => route.path === path

function toggleMobileMenu() {
  isMobileMenuOpen.value = !isMobileMenuOpen.value
}
</script>

<template>
  <!-- Auth Pages (no sidebar) -->
  <template v-if="!showSidebar">
    <RouterView />
  </template>

  <!-- App Pages (sidebar + main content) -->
  <div v-else class="flex min-h-screen bg-gray-50">
    <!-- Mobile Overlay -->
    <div
      v-if="isMobileMenuOpen"
      class="fixed inset-0 z-40 bg-black/50 lg:hidden"
      @click="toggleMobileMenu"
    />

    <!-- Sidebar -->
    <aside
      class="fixed inset-y-0 left-0 z-50 w-64 transform bg-slate-900 text-white transition-transform duration-200 lg:static lg:translate-x-0"
      :class="isMobileMenuOpen ? 'translate-x-0' : '-translate-x-full'"
    >
      <div class="flex h-16 items-center border-b border-slate-700 px-6">
        <span class="text-xl font-bold tracking-wide">Admin POS</span>
      </div>

      <nav class="mt-4 flex flex-col gap-1 px-3">
        <RouterLink
          v-for="item in navItems"
          :key="item.path"
          :to="item.path"
          class="flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors"
          :class="
            isActive(item.path)
              ? 'bg-slate-800 text-white'
              : 'text-slate-400 hover:bg-slate-800 hover:text-white'
          "
          @click="isMobileMenuOpen = false"
        >
          <component :is="item.icon" class="h-5 w-5 shrink-0" />
          {{ item.name }}
        </RouterLink>
      </nav>
    </aside>

    <!-- Main Content -->
    <div class="flex flex-1 flex-col">
      <!-- Mobile Header -->
      <header class="flex h-16 items-center gap-4 border-b border-gray-200 bg-white px-4 lg:hidden">
        <button
          class="flex items-center justify-center rounded-lg p-2 text-gray-600 hover:bg-gray-100"
          @click="toggleMobileMenu"
          aria-label="Toggle menu"
        >
          <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M4 5h16"/><path d="M4 12h16"/><path d="M4 19h16"/>
          </svg>
        </button>
        <span class="text-lg font-semibold">Admin POS</span>
      </header>

      <PageNavbar />

      <main class="flex-1 p-6">
        <RouterView />
      </main>
    </div>
  </div>
</template>
