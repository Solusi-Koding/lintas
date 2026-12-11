<script lang="ts">
  import { onMount, type Snippet } from 'svelte';
  import { api, type User } from '../lib/api';
  import { navigate, router } from '../lib/router.svelte';
  import BrandLogo from './BrandLogo.svelte';
  import {
    Bus,
    CalendarClock,
    CreditCard,
    FileSpreadsheet,
    LayoutDashboard,
    LogOut,
    MapPinned,
    Settings,
    Ticket,
    BarChart3,
    Users,
    UserCog,
    ExternalLink,
    Menu,
    X,
    ChevronDown,
    PanelLeftClose,
    PanelLeftOpen,
  } from '@lucide/svelte';

  let {
    user,
    logoUrl = '',
    demo = false,
    onLogout,
    children,
  }: {
    user: User;
    logoUrl?: string;
    demo?: boolean;
    onLogout: () => void;
    children: Snippet;
  } = $props();

  let mobileNavOpen = $state(false);
  let collapsed = $state(false);
  let closedGroups = $state<Record<string, boolean>>({});

  const menuGroups = [
    {
      id: 'ops',
      label: 'Operasional',
      items: [
        { path: '/admin', label: 'Dashboard', icon: LayoutDashboard, exact: true, roles: ['admin', 'finance', 'operator'] },
        { path: '/admin/schedules', label: 'Jadwal & Manifest', icon: CalendarClock, exact: false, roles: ['admin', 'finance', 'operator'] },
        { path: '/admin/bookings', label: 'Tiket & Loket', icon: Ticket, exact: false, roles: ['admin', 'finance', 'operator'] },
        { path: '/admin/customers', label: 'Penumpang & Klien', icon: Users, exact: false, roles: ['admin', 'finance', 'operator'] },
      ],
    },
    {
      id: 'fleet',
      label: 'Armada & Jaringan',
      items: [
        { path: '/admin/fleet', label: 'Armada & Driver', icon: Bus, exact: false, roles: ['admin', 'operator'] },
        { path: '/admin/routes', label: 'Pool, Rute & Tarif', icon: MapPinned, exact: false, roles: ['admin', 'operator'] },
      ],
    },
    {
      id: 'finance',
      label: 'Keuangan',
      items: [
        { path: '/admin/finance', label: 'Laporan Keuangan', icon: BarChart3, exact: false, roles: ['admin', 'finance'] },
        { path: '/admin/invoices', label: 'Invoice Korporat', icon: FileSpreadsheet, exact: false, roles: ['admin', 'finance'] },
        { path: '/admin/expenses', label: 'Biaya Operasional', icon: CreditCard, exact: false, roles: ['admin', 'finance'] },
      ],
    },
    {
      id: 'system',
      label: 'Sistem',
      items: [
        { path: '/admin/users', label: 'Staf & Akses', icon: UserCog, exact: false, roles: ['admin'] },
        { path: '/admin/settings', label: 'Profil Travel', icon: Settings, exact: false, roles: ['admin'] },
      ],
    },
  ];

  const visibleGroups = $derived(
    menuGroups
      .map((g) => ({
        ...g,
        items: g.items.filter((i) => i.roles.includes(user.role)),
      }))
      .filter((g) => g.items.length > 0),
  );

  const activeTitle = $derived.by(() => {
    for (const g of visibleGroups) {
      for (const it of g.items) {
        if (isActive(it.path, it.exact)) return `${g.label} / ${it.label}`;
      }
    }
    return 'Admin Lintas Eksekutif';
  });

  function isActive(path: string, exact = false): boolean {
    if (exact) return router.path === path;
    return router.path === path || router.path.startsWith(path + '/');
  }

  function toggleGroup(id: string) {
    closedGroups = { ...closedGroups, [id]: !closedGroups[id] };
  }

  function toggleCollapse() {
    collapsed = !collapsed;
    try {
      localStorage.setItem('lintas_sidebar_collapsed', collapsed ? '1' : '0');
    } catch {
      // ignore
    }
  }

  async function handleLogout() {
    try {
      await api.post('/api/auth/logout');
    } finally {
      onLogout();
      navigate('/admin/login', true);
    }
  }

  function go(path: string) {
    mobileNavOpen = false;
    navigate(path);
  }

  onMount(() => {
    try {
      collapsed = localStorage.getItem('lintas_sidebar_collapsed') === '1';
    } catch {
      // ignore
    }
  });
</script>

<div class="min-h-screen flex bg-[#FAF8F4] text-[#0F2A24]">
  <!-- Forest Control Sidebar -->
  <aside
    class={`hidden lg:flex lg:flex-col lg:sticky lg:top-0 lg:h-screen bg-[#0A201B] text-emerald-50 border-r border-white/10 shrink-0 transition-all duration-200 no-print ${
      collapsed ? 'w-[76px]' : 'w-64'
    }`}
  >
    <div class="h-[2px] w-full bg-gradient-to-r from-[#E5A93C] via-emerald-400/70 to-transparent"></div>
    <div class="h-16 px-4 flex items-center justify-between border-b border-white/10 shrink-0">
      <div class="flex items-center gap-2.5 min-w-0">
        <BrandLogo size={36} {logoUrl} />
        {#if !collapsed}
          <div class="min-w-0">
            <div class="font-bold text-sm text-white font-display leading-tight truncate">Admin Lintas</div>
            <div class="text-[11px] text-emerald-200/65 truncate">Operasional &amp; Tiket</div>
          </div>
        {/if}
      </div>
      <button
        type="button"
        onclick={toggleCollapse}
        title={collapsed ? 'Perluas Sidebar' : 'Ciutkan Sidebar'}
        aria-label={collapsed ? 'Perluas Sidebar' : 'Ciutkan Sidebar'}
        class="p-1.5 rounded-lg text-emerald-200/70 hover:bg-white/10 hover:text-white shrink-0 cursor-pointer"
      >
        {#if collapsed}
          <PanelLeftOpen class="w-4 h-4" />
        {:else}
          <PanelLeftClose class="w-4 h-4" />
        {/if}
      </button>
    </div>

    <nav class="flex-1 px-2.5 py-4 space-y-4 overflow-y-auto no-scrollbar" aria-label="Menu Admin">
      {#each visibleGroups as group}
        <div class="space-y-1">
          {#if !collapsed}
            <button
              type="button"
              onclick={() => toggleGroup(group.id)}
              class="w-full px-2.5 py-1 flex items-center justify-between text-[10px] font-mono font-semibold uppercase tracking-widest text-emerald-200/55 hover:text-[#E5A93C] cursor-pointer bg-transparent border-0"
            >
              <span>{group.label}</span>
              <ChevronDown class={`w-3 h-3 transition-transform ${closedGroups[group.id] ? '-rotate-90' : ''}`} />
            </button>
          {:else}
            <div class="mx-2 border-t border-white/10 my-1"></div>
          {/if}

          {#if collapsed || !closedGroups[group.id]}
            <div class="space-y-0.5">
              {#each group.items as item}
                {@const active = isActive(item.path, item.exact)}
                <button
                  type="button"
                  onclick={() => go(item.path)}
                  title={collapsed ? item.label : undefined}
                  class={`flex w-full items-center gap-2.5 px-3 py-2.5 rounded-xl text-xs font-semibold transition-all cursor-pointer border-0 text-left ${
                    collapsed ? 'justify-center px-0' : ''
                  } ${
                    active
                      ? 'bg-[#D96B27] text-white shadow-xs'
                      : 'bg-transparent text-emerald-100/80 hover:bg-white/10 hover:text-white'
                  }`}
                >
                  <item.icon class="w-4 h-4 shrink-0" />
                  {#if !collapsed}
                    <span class="truncate">{item.label}</span>
                  {/if}
                </button>
              {/each}
            </div>
          {/if}
        </div>
      {/each}
    </nav>

    <div class="p-3 border-t border-white/10 space-y-2 shrink-0">
      <a
        href="/"
        onclick={(e) => {
          e.preventDefault();
          go('/');
        }}
        title={collapsed ? 'Portal Publik' : undefined}
        class={`flex items-center px-3 py-2 rounded-xl text-xs font-mono font-medium text-emerald-100 bg-white/5 hover:bg-white/10 ${
          collapsed ? 'justify-center px-0' : 'justify-between'
        }`}
      >
        {#if !collapsed}<span>PORTAL PUBLIK</span>{/if}
        <ExternalLink class="w-3.5 h-3.5 shrink-0" />
      </a>
      <button
        type="button"
        onclick={handleLogout}
        title={collapsed ? `Keluar (${user.name})` : undefined}
        class={`w-full flex items-center gap-2 px-3 py-2 rounded-xl text-xs font-medium text-rose-300 hover:bg-rose-950/50 transition-colors cursor-pointer bg-transparent border-0 ${
          collapsed ? 'justify-center px-0' : ''
        }`}
      >
        <LogOut class="w-4 h-4 shrink-0" />
        {#if !collapsed}<span class="truncate">Keluar ({user.name})</span>{/if}
      </button>
    </div>
  </aside>

  <!-- Main Workspace -->
  <div class="flex-1 flex flex-col min-w-0">
    <header class="sticky top-0 z-30 h-16 bg-white/95 backdrop-blur border-b border-[#E5E1D8] px-4 sm:px-6 flex items-center justify-between gap-4 no-print">
      <div class="flex items-center gap-3 min-w-0">
        <button
          type="button"
          class="lg:hidden p-2 rounded-lg text-[#0F2A24] hover:bg-[#FAF8F4] cursor-pointer"
          onclick={() => (mobileNavOpen = true)}
          aria-label="Menu"
        >
          <Menu class="w-5 h-5" />
        </button>
        <span class="text-xs font-mono font-semibold uppercase tracking-wider text-[#445B55] truncate">
          {activeTitle}
        </span>
        {#if demo}
          <span class="hidden md:inline-flex px-2 py-0.5 rounded-full bg-amber-100 text-amber-900 border border-amber-300 text-[10px] font-mono font-bold uppercase">
            Demo • Reset 00:00 WIB
          </span>
        {/if}
      </div>

      <div class="flex items-center gap-3 shrink-0">
        <div class="text-right hidden sm:block">
          <div class="text-sm font-bold text-[#0F2A24]">{user.name}</div>
          <div class="text-[10px] font-mono text-[#D96B27] font-semibold uppercase tracking-wider">{user.role}</div>
        </div>
        <button
          type="button"
          onclick={handleLogout}
          class="lg:hidden px-3 py-1.5 rounded-lg text-xs font-semibold bg-[#0F2A24] text-white cursor-pointer"
        >
          Keluar
        </button>
      </div>
    </header>

    <main class="flex-1 p-4 sm:p-6 lg:p-8 max-w-7xl w-full mx-auto">
      {@render children()}
    </main>
  </div>
</div>

<!-- Mobile Slide-Over Drawer -->
{#if mobileNavOpen}
  <div class="fixed inset-0 z-50 lg:hidden flex no-print">
    <button
      type="button"
      aria-label="Tutup Menu"
      onclick={() => (mobileNavOpen = false)}
      class="fixed inset-0 bg-black/50 backdrop-blur-xs"
    ></button>
    <aside class="relative w-72 max-w-[85vw] bg-[#0A201B] text-emerald-50 flex flex-col h-full shadow-2xl">
      <div class="h-16 px-4 flex items-center justify-between border-b border-white/10">
        <div class="flex items-center gap-2.5">
          <BrandLogo size={34} {logoUrl} />
          <div>
            <div class="font-bold text-sm text-white font-display">Admin Lintas</div>
            <div class="text-[10px] font-mono text-[#E5A93C] uppercase">{user.role}</div>
          </div>
        </div>
        <button type="button" onclick={() => (mobileNavOpen = false)} class="p-2 rounded-lg text-white/80" aria-label="Tutup">
          <X class="w-5 h-5" />
        </button>
      </div>
      <nav class="flex-1 p-3 space-y-4 overflow-y-auto">
        {#each visibleGroups as group}
          <div class="space-y-1">
            <div class="px-2.5 text-[10px] font-mono font-semibold uppercase tracking-widest text-emerald-200/55">
              {group.label}
            </div>
            {#each group.items as item}
              <button
                type="button"
                onclick={() => go(item.path)}
                class={`flex w-full items-center gap-2.5 px-3 py-2.5 rounded-xl text-xs font-semibold border-0 text-left cursor-pointer ${
                  isActive(item.path, item.exact)
                    ? 'bg-[#D96B27] text-white'
                    : 'bg-transparent text-emerald-100/85 hover:bg-white/10'
                }`}
              >
                <item.icon class="w-4 h-4 shrink-0" />
                <span>{item.label}</span>
              </button>
            {/each}
          </div>
        {/each}
      </nav>
    </aside>
  </div>
{/if}
