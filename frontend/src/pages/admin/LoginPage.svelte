<script lang="ts">
  import { Lock, Mail, ArrowRight, ArrowLeft } from '@lucide/svelte';
  import { api, type User } from '../../lib/api';
  import { navigate } from '../../lib/router.svelte';
  import BrandLogo from '../../components/BrandLogo.svelte';

  let { logoUrl = '', onLogin }: { logoUrl?: string; onLogin: (u: User) => void } = $props();

  let email = $state('admin@lintas.id');
  let password = $state('password');
  let remember = $state(true);
  let loading = $state(false);
  let errorMsg = $state('');

  async function handleSubmit(e: Event) {
    e.preventDefault();
    loading = true;
    errorMsg = '';
    try {
      const res = await api.post<{ user: User }>('/api/auth/login', {
        email,
        password,
        remember,
      });
      onLogin(res.user);
      navigate('/admin', true);
    } catch (err: any) {
      errorMsg = err?.message || 'Gagal masuk ke sistem.';
    } finally {
      loading = false;
    }
  }

  function fillDemo(demoEmail: string) {
    email = demoEmail;
    password = 'password';
  }
</script>

<div class="min-h-screen flex items-center justify-center bg-[#0A1D19] bg-forest-grid px-4 py-12">
  <div class="w-full max-w-md space-y-4">
    <a
      href="/"
      onclick={(e) => {
        e.preventDefault();
        navigate('/');
      }}
      class="inline-flex items-center gap-1.5 text-xs font-mono text-emerald-200/80 hover:text-white"
    >
      <ArrowLeft class="w-3.5 h-3.5" /> Kembali ke Portal Publik
    </a>

    <div class="rounded-2xl bg-white border border-[#DFDBD2] shadow-2xl overflow-hidden">
      <div class="h-1.5 w-full lintas-stripe"></div>
      <div class="p-7 sm:p-8 space-y-6">
        <div class="flex items-center gap-3">
          <BrandLogo size={44} {logoUrl} />
          <div>
            <h1 class="text-xl font-bold text-[#0F2A24] font-display">Portal Staf Lintas</h1>
            <p class="text-xs text-[#445B55]">Kelola jadwal, manifest kursi, loket, dan keuangan</p>
          </div>
        </div>

        <form onsubmit={handleSubmit} class="space-y-4">
          <div>
            <label for="login-email" class="block text-xs font-semibold text-[#445B55] mb-1.5">Email Staf</label>
            <div class="relative">
              <Mail class="w-4 h-4 text-[#445B55] absolute left-3.5 top-1/2 -translate-y-1/2" />
              <input
                id="login-email"
                type="email"
                required
                bind:value={email}
                class="w-full pl-10 pr-4 py-3 rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm focus:border-[#0F2A24] focus:bg-white focus:outline-none"
              />
            </div>
          </div>

          <div>
            <label for="login-pass" class="block text-xs font-semibold text-[#445B55] mb-1.5">Kata Sandi</label>
            <div class="relative">
              <Lock class="w-4 h-4 text-[#445B55] absolute left-3.5 top-1/2 -translate-y-1/2" />
              <input
                id="login-pass"
                type="password"
                required
                bind:value={password}
                class="w-full pl-10 pr-4 py-3 rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm focus:border-[#0F2A24] focus:bg-white focus:outline-none"
              />
            </div>
          </div>

          <label class="flex items-center gap-2 text-xs text-[#445B55] cursor-pointer">
            <input type="checkbox" bind:checked={remember} />
            <span>Pertahankan sesi login</span>
          </label>

          {#if errorMsg}
            <div class="rounded-xl bg-rose-50 border border-rose-200 px-3.5 py-2.5 text-xs text-rose-700 font-medium">
              {errorMsg}
            </div>
          {/if}

          <button
            type="submit"
            disabled={loading}
            class="w-full py-3.5 rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-white font-bold text-sm inline-flex items-center justify-center gap-2 cursor-pointer transition-colors"
          >
            <span>{loading ? 'Memeriksa…' : 'Masuk ke Portal Admin'}</span>
            <ArrowRight class="w-4 h-4" />
          </button>
        </form>

        <div class="pt-4 border-t border-[#EFECE5] space-y-2">
          <div class="text-[11px] font-mono uppercase text-[#445B55]">Akun Demo (password: password)</div>
          <div class="flex flex-wrap gap-2">
            <button type="button" onclick={() => fillDemo('admin@lintas.id')} class="px-3 py-1.5 rounded-lg bg-[#FAF8F4] border border-[#DFDBD2] hover:border-[#0F2A24] text-xs font-semibold cursor-pointer">
              Admin
            </button>
            <button type="button" onclick={() => fillDemo('finance@lintas.id')} class="px-3 py-1.5 rounded-lg bg-[#FAF8F4] border border-[#DFDBD2] hover:border-[#0F2A24] text-xs font-semibold cursor-pointer">
              Finance
            </button>
            <button type="button" onclick={() => fillDemo('ops.bdg@lintas.id')} class="px-3 py-1.5 rounded-lg bg-[#FAF8F4] border border-[#DFDBD2] hover:border-[#0F2A24] text-xs font-semibold cursor-pointer">
              Operator Pool
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</div>
