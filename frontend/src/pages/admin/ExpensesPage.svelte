<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Expense, type PageMeta, type Pool } from '../../lib/api';
  import { formatDateID, formatIDR, todayISO } from '../../lib/format';
  import Pagination from '../../components/Pagination.svelte';

  let expenses = $state<Expense[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 20, total: 0, last_page: 1 });
  let categories = $state<Record<string, string>>({});
  let pools = $state<Pool[]>([]);
  let loading = $state(true);

  let showModal = $state(false);
  let form = $state({
    pool_id: '',
    category: 'fuel',
    description: '',
    amount: 0,
    expense_date: todayISO(),
    payment_method: 'cash',
    reference_no: '',
  });
  let err = $state('');

  onMount(async () => {
    const pRes = await api.get<{ pools: Pool[] }>('/api/admin/pools');
    pools = pRes.pools || [];
    await loadExpenses(1);
  });

  async function loadExpenses(page = 1) {
    loading = true;
    try {
      const res = await api.get<{ expenses: Expense[]; meta: PageMeta; categories: Record<string, string> }>(
        `/api/admin/expenses?page=${page}&per_page=20`
      );
      expenses = res.expenses || [];
      meta = res.meta;
      categories = res.categories || {};
    } finally {
      loading = false;
    }
  }

  async function submitExpense(e: Event) {
    e.preventDefault();
    err = '';
    try {
      await api.post('/api/admin/expenses', {
        pool_id: form.pool_id ? Number(form.pool_id) : null,
        category: form.category,
        description: form.description,
        amount: Number(form.amount),
        expense_date: form.expense_date,
        payment_method: form.payment_method,
        reference_no: form.reference_no,
      });
      showModal = false;
      await loadExpenses(1);
    } catch (e2: any) {
      err = e2?.message || 'Gagal mencatat biaya.';
    }
  }

  async function deleteExp(exp: Expense) {
    if (!confirm(`Hapus catatan biaya ${exp.expense_number} (${exp.description})?`)) return;
    await api.del(`/api/admin/expenses/${exp.id}`);
    await loadExpenses(meta.page);
  }
</script>

<div class="space-y-6">
  <div class="flex flex-col gap-4 border-b border-black/8 pb-5 sm:flex-row sm:items-end sm:justify-between">
    <div>
      <p class="text-[11px] font-bold uppercase tracking-widest text-[#D96B27]">Pengeluaran Operasional</p>
      <h1 class="mt-1 font-display text-3xl font-bold text-[#0F2A24]">Biaya Armada &amp; Pool</h1>
      <p class="mt-1 text-sm text-black/55">
        Catat pengeluaran solar/BBM, tol Trans-Jawa, uang jalan pengemudi, servis armada, dan snack kabin.
      </p>
    </div>
    <button
      type="button"
      onclick={() => {
        form.description = '';
        form.amount = 0;
        err = '';
        showModal = true;
      }}
      class="rounded-xl bg-[#0F2A24] px-4 py-2.5 text-xs font-semibold text-white transition-colors hover:bg-[#19453B] cursor-pointer"
    >
      + Catat Biaya
    </button>
  </div>

  <div class="overflow-hidden rounded-2xl border border-black/8 bg-white shadow-xs">
    {#if loading}
      <div class="p-8 text-center text-sm text-black/45">Memuat catatan biaya…</div>
    {:else if expenses.length === 0}
      <div class="p-8 text-center text-sm text-black/45">Belum ada pengeluaran operasional tercatat.</div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full border-collapse text-left text-sm">
          <thead>
            <tr class="border-b border-black/8 bg-[#FAF8F4] text-[11px] font-bold uppercase tracking-wider text-black/50">
              <th class="px-4 py-3">No. &amp; Tanggal</th>
              <th class="px-4 py-3">Kategori</th>
              <th class="px-4 py-3">Keterangan</th>
              <th class="px-4 py-3">Pool</th>
              <th class="px-4 py-3 text-right">Nominal</th>
              <th class="px-4 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-black/6">
            {#each expenses as exp}
              <tr class="transition-colors hover:bg-[#FAF8F4]/70">
                <td class="px-4 py-3.5">
                  <div class="font-mono text-xs font-semibold text-[#0F2A24]">{exp.expense_number}</div>
                  <div class="text-xs text-black/45">{formatDateID(exp.expense_date)}</div>
                </td>
                <td class="px-4 py-3.5">
                  <span class="rounded-md bg-[#0F2A24]/8 px-2.5 py-0.5 text-[11px] font-semibold text-[#0F2A24]">
                    {categories[exp.category] || exp.category}
                  </span>
                </td>
                <td class="px-4 py-3.5 font-medium text-[#0F2A24]">{exp.description}</td>
                <td class="px-4 py-3.5 text-xs text-black/55">{exp.pool_name || 'Kantor Pusat'}</td>
                <td class="px-4 py-3.5 text-right font-semibold tabular-nums text-[#D96B27]">
                  {formatIDR(exp.amount)}
                </td>
                <td class="px-4 py-3.5 text-right">
                  <button
                    type="button"
                    onclick={() => deleteExp(exp)}
                    class="rounded-lg border border-red-200 px-3 py-1.5 text-xs font-semibold text-red-700 transition-colors hover:bg-red-50 cursor-pointer"
                  >
                    Hapus
                  </button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <div class="px-4 pb-4">
        <Pagination {meta} onPageChange={(p) => loadExpenses(p)} />
      </div>
    {/if}
  </div>
</div>

{#if showModal}
  <div class="fixed inset-0 z-[400] flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
    <div class="w-full max-w-md rounded-2xl border border-black/10 bg-white p-6 shadow-2xl space-y-4">
      <h2 class="font-display text-2xl font-bold text-[#0F2A24]">Catat Biaya Operasional</h2>
      <form onsubmit={submitExpense} class="space-y-3.5">
        <div>
          <label for="e-cat" class="mb-1 block text-xs font-semibold text-black/60">Kategori</label>
          <select
            id="e-cat"
            bind:value={form.category}
            class="w-full rounded-xl border border-black/15 bg-white px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          >
            {#each Object.entries(categories) as [k, v]}
              <option value={k}>{v}</option>
            {/each}
          </select>
        </div>
        <div>
          <label for="e-desc" class="mb-1 block text-xs font-semibold text-black/60">Keterangan *</label>
          <input
            id="e-desc"
            type="text"
            required
            bind:value={form.description}
            placeholder="Mis. BBM Solar Armada B 7101 LTX"
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="e-amt" class="mb-1 block text-xs font-semibold text-black/60">Nominal (IDR) *</label>
            <input
              id="e-amt"
              type="number"
              min="1"
              required
              bind:value={form.amount}
              class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            />
          </div>
          <div>
            <label for="e-dt" class="mb-1 block text-xs font-semibold text-black/60">Tanggal *</label>
            <input
              id="e-dt"
              type="date"
              required
              bind:value={form.expense_date}
              class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            />
          </div>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="e-pool" class="mb-1 block text-xs font-semibold text-black/60">Pool</label>
            <select
              id="e-pool"
              bind:value={form.pool_id}
              class="w-full rounded-xl border border-black/15 bg-white px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            >
              <option value="">Kantor Pusat</option>
              {#each pools as p}
                <option value={String(p.id)}>{p.name}</option>
              {/each}
            </select>
          </div>
          <div>
            <label for="e-mth" class="mb-1 block text-xs font-semibold text-black/60">Metode</label>
            <select
              id="e-mth"
              bind:value={form.payment_method}
              class="w-full rounded-xl border border-black/15 bg-white px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            >
              <option value="cash">Kas Tunai</option>
              <option value="transfer">Transfer</option>
            </select>
          </div>
        </div>
        {#if err}
          <p class="rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-red-700">{err}</p>
        {/if}
        <div class="flex justify-end gap-2 border-t border-black/8 pt-3.5">
          <button
            type="button"
            onclick={() => (showModal = false)}
            class="rounded-xl border border-black/15 px-4 py-2 text-xs font-semibold text-[#0F2A24] hover:bg-black/5 cursor-pointer"
          >
            Batal
          </button>
          <button
            type="submit"
            class="rounded-xl bg-[#0F2A24] px-5 py-2 text-xs font-semibold text-white hover:bg-[#19453B] cursor-pointer"
          >
            Simpan
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}
