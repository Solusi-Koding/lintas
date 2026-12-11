<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type CompanySetting, type User } from './lib/api';
  import { navigate, router } from './lib/router.svelte';

  import PublicLayout from './components/PublicLayout.svelte';
  import AdminLayout from './components/AdminLayout.svelte';

  import HomePage from './pages/public/HomePage.svelte';
  import BookingPage from './pages/public/BookingPage.svelte';
  import TicketCheckPage from './pages/public/TicketCheckPage.svelte';

  import LoginPage from './pages/admin/LoginPage.svelte';
  import DashboardPage from './pages/admin/DashboardPage.svelte';
  import SchedulesPage from './pages/admin/SchedulesPage.svelte';
  import BookingsPage from './pages/admin/BookingsPage.svelte';
  import FleetPage from './pages/admin/FleetPage.svelte';
  import RoutesPage from './pages/admin/RoutesPage.svelte';
  import CustomersPage from './pages/admin/CustomersPage.svelte';
  import InvoicesPage from './pages/admin/InvoicesPage.svelte';
  import ExpensesPage from './pages/admin/ExpensesPage.svelte';
  import FinancePage from './pages/admin/FinancePage.svelte';
  import UsersPage from './pages/admin/UsersPage.svelte';
  import SettingsPage from './pages/admin/SettingsPage.svelte';

  let company = $state<CompanySetting | null>(null);
  let demoMode = $state(false);
  let user = $state<User | null>(null);
  let authChecked = $state(false);

  const isAdminRoute = $derived(router.path === '/admin' || router.path.startsWith('/admin/'));
  const isLoginRoute = $derived(router.path === '/admin/login');
  const ticketCodeParam = $derived.by(() => {
    if (router.path.startsWith('/cek-tiket/')) {
      return decodeURIComponent(router.path.slice('/cek-tiket/'.length));
    }
    return '';
  });

  async function checkAuth() {
    try {
      const res = await api.get<{ user: User }>('/api/auth/me');
      user = res.user;
    } catch {
      user = null;
    } finally {
      authChecked = true;
    }
  }

  onMount(async () => {
    checkAuth();
    try {
      const prof = await api.get<{ company: CompanySetting; demo?: boolean }>('/api/public/profile');
      company = prof.company;
      demoMode = Boolean(prof.demo);
    } catch {
      // ignore on boot
    }
  });

  $effect(() => {
    if (typeof document !== 'undefined') {
      const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
      if (link) {
        link.href = company?.logo_url || '/favicon.svg';
      }
    }
    if (authChecked && isAdminRoute && !isLoginRoute && !user) {
      navigate('/admin/login', true);
    } else if (authChecked && isLoginRoute && user) {
      navigate('/admin', true);
    }
  });
</script>

{#if isLoginRoute}
  <LoginPage logoUrl={company?.logo_url || ''} onLogin={(u) => (user = u)} />
{:else if isAdminRoute}
  {#if !authChecked}
    <div class="min-h-screen flex items-center justify-center bg-[var(--color-paper)] font-label text-sm text-[var(--color-muted)]">
      Memeriksa sesi admin…
    </div>
  {:else if user}
    <AdminLayout {user} logoUrl={company?.logo_url || ''} demo={demoMode} onLogout={() => (user = null)}>
      {#if router.path === '/admin'}
        <DashboardPage />
      {:else if router.path === '/admin/schedules'}
        <SchedulesPage />
      {:else if router.path === '/admin/bookings'}
        <BookingsPage />
      {:else if router.path === '/admin/fleet'}
        <FleetPage userRole={user.role} />
      {:else if router.path === '/admin/routes'}
        <RoutesPage userRole={user.role} />
      {:else if router.path === '/admin/customers'}
        <CustomersPage />
      {:else if router.path === '/admin/invoices'}
        <InvoicesPage />
      {:else if router.path === '/admin/expenses'}
        <ExpensesPage />
      {:else if router.path === '/admin/finance'}
        <FinancePage />
      {:else if router.path === '/admin/users'}
        <UsersPage />
      {:else if router.path === '/admin/settings'}
        <SettingsPage onSettingsUpdated={(s) => (company = s)} />
      {:else}
        <DashboardPage />
      {/if}
    </AdminLayout>
  {/if}
{:else}
  <PublicLayout {company} demo={demoMode}>
    {#if router.path === '/pesan'}
      <BookingPage {company} />
    {:else if router.path === '/cek-tiket' || router.path.startsWith('/cek-tiket/')}
      <TicketCheckPage initialCode={ticketCodeParam} />
    {:else}
      <HomePage onCompanyLoaded={(c) => (company = c)} />
    {/if}
  </PublicLayout>
{/if}
