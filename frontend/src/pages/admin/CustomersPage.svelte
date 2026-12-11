<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Customer, type PageMeta } from '../../lib/api';
  import { formatIDR } from '../../lib/format';
  import Pagination from '../../components/Pagination.svelte';

  let customers = $state<Customer[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 20, total: 0, last_page: 1 });
  let loading = $state(true);
  let search = $state('');
  let typeFilter = $state('');
  let actionErr = $state('');

  let showModal = $state(false);
  let editId = $state<number | null>(null);
  let form = $state({
    code: '',
    name: '',
    type: 'individual',
    contact_person: '',
    phone: '',
    email: '',
    address: '',
    city: '',
    id_number: '',
    credit_limit: 0,
    payment_terms_days: 0,
    is_active: true,
  });
  let err = $state('');

  onMount(() => loadCustomers(1));

  async function loadCustomers(page = 1) {
    loading = true;
    try {
      const qs = new URLSearchParams({ page: String(page), per_page: '20' });
      if (search.trim()) qs.set('search', search.trim());
      if (typeFilter) qs.set('type', typeFilter);
      const res = await api.get<{ customers: Customer[]; meta: PageMeta }>(`/api/admin/customers?${qs.toString()}`);
      customers = res.customers || [];
      meta = res.meta;
    } finally {
      loading = false;
    }
  }

  function openNew() {
    editId = null;
    form = {
      code: '',
      name: '',
      type: 'individual',
      contact_person: '',
      phone: '',
      email: '',
      address: '',
      city: '',
      id_number: '',
      credit_limit: 0,
      payment_terms_days: 0,
      is_active: true,
    };
    err = '';
    showModal = true;
  }

  function openEdit(c: Customer) {
    editId = c.id;
    form = {
      code: c.code,
      name: c.name,
      type: c.type,
      contact_person: c.contact_person || '',
      phone: c.phone,
      email: c.email || '',
      address: c.address || '',
      city: c.city || '',
      id_number: c.id_number || '',
      credit_limit: c.credit_limit,
      payment_terms_days: c.payment_terms_days,
      is_active: c.is_active,
    };
    err = '';
    showModal = true;
  }

  async function save(e: Event) {
    e.preventDefault();
    err = '';
    try {
      const payload = {
        ...form,
        credit_limit: Number(form.credit_limit) || 0,
        payment_terms_days: Number(form.payment_terms_days) || 0,
      };
      if (editId) {
        await api.put(`/api/admin/customers/${editId}`, payload);
      } else {
        await api.post('/api/admin/customers', payload);
      }
      showModal = false;
      await loadCustomers(meta.page);
    } catch (e2: any) {
      err = e2?.message || 'Gagal menyimpan data pelanggan.';
    }
  }

  async function removeCustomer(c: Customer) {
    actionErr = '';
    if (!confirm(`Hapus pelanggan ${c.name}?`)) return;
    try {
      await api.del(`/api/admin/customers/${c.id}`);
      await loadCustomers(meta.page);
    } catch (e2: any) {
      actionErr = e2?.message || 'Tidak dapat menghapus pelanggan yang masih memiliki riwayat booking.';
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-col gap-4 border-b border-black/8 pb-5 sm:flex-row sm:items-end sm:justify-between">
    <div>
      <p class="text-[11px] font-bold uppercase tracking-widest text-[#D96B27]">Database Pelanggan</p>
      <h1 class="mt-1 font-display text-3xl font-bold text-[#0F2A24]">Penumpang &amp; Klien Korporat</h1>
      <p class="mt-1 text-sm text-black/55">
        Data penumpang tetap dan perusahaan mitra perjalanan dinas.
      </p>
    </div>
    <button
      type="button"
      onclick={openNew}
      class="rounded-xl bg-[#0F2A24] px-4 py-2.5 text-xs font-semibold text-white transition-colors hover:bg-[#19453B] cursor-pointer"
    >
      + Tambah Klien
    </button>
  </div>

  {#if actionErr}
    <div class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs font-medium text-red-700">
      {actionErr}
    </div>
  {/if}

  <form
    onsubmit={(e) => {
      e.preventDefault();
      loadCustomers(1);
    }}
    class="grid grid-cols-1 gap-3 rounded-2xl border border-black/8 bg-white p-4 shadow-xs sm:grid-cols-12"
  >
    <input
      type="text"
      bind:value={search}
      placeholder="Cari nama, kode, atau nomor HP…"
      class="sm:col-span-6 rounded-xl border border-black/15 px-3.5 py-2.5 text-sm outline-none focus:border-[#0F2A24]"
    />
    <select
      bind:value={typeFilter}
      class="sm:col-span-4 rounded-xl border border-black/15 bg-white px-3.5 py-2.5 text-sm outline-none focus:border-[#0F2A24]"
    >
      <option value="">Semua tipe</option>
      <option value="corporate">Korporat</option>
      <option value="individual">Individu</option>
    </select>
    <button
      type="submit"
      class="sm:col-span-2 rounded-xl bg-[#0F2A24] px-4 py-2.5 text-xs font-semibold text-white transition-colors hover:bg-[#19453B] cursor-pointer"
    >
      Filter
    </button>
  </form>

  <div class="overflow-hidden rounded-2xl border border-black/8 bg-white shadow-xs">
    {#if loading}
      <div class="p-8 text-center text-sm text-black/45">Memuat data pelanggan…</div>
    {:else if customers.length === 0}
      <div class="p-8 text-center text-sm text-black/45">Belum ada data pelanggan yang sesuai.</div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full border-collapse text-left text-sm">
          <thead>
            <tr class="border-b border-black/8 bg-[#FAF8F4] text-[11px] font-bold uppercase tracking-wider text-black/50">
              <th class="px-4 py-3">Kode</th>
              <th class="px-4 py-3">Nama &amp; Tipe</th>
              <th class="px-4 py-3">Kontak</th>
              <th class="px-4 py-3 text-right">Total Trip</th>
              <th class="px-4 py-3 text-right">Saldo Piutang</th>
              <th class="px-4 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-black/6">
            {#each customers as c}
              <tr class="transition-colors hover:bg-[#FAF8F4]/70">
                <td class="px-4 py-3.5 font-mono text-xs font-semibold text-[#0F2A24]">{c.code}</td>
                <td class="px-4 py-3.5">
                  <div class="font-semibold text-[#0F2A24]">{c.name}</div>
                  <div class="mt-0.5 flex items-center gap-2 text-xs text-black/50">
                    <span class={`rounded-md px-2 py-0.5 text-[10px] font-bold uppercase ${c.type === 'corporate' ? 'bg-amber-100 text-amber-800' : 'bg-emerald-100 text-emerald-800'}`}>
                      {c.type === 'corporate' ? 'Korporat' : 'Individu'}
                    </span>
                    <span>{c.city || '-'}</span>
                  </div>
                </td>
                <td class="px-4 py-3.5 text-xs">
                  <div class="font-medium text-[#0F2A24]">{c.phone}</div>
                  <div class="text-black/45">{c.email || '-'}</div>
                </td>
                <td class="px-4 py-3.5 text-right font-semibold tabular-nums text-[#0F2A24]">
                  {c.total_bookings ?? 0}
                </td>
                <td class="px-4 py-3.5 text-right font-semibold tabular-nums text-[#0F2A24]">
                  {formatIDR(c.outstanding_balance ?? 0)}
                </td>
                <td class="px-4 py-3.5 text-right space-x-1.5 whitespace-nowrap">
                  <button
                    type="button"
                    onclick={() => openEdit(c)}
                    class="rounded-lg border border-black/15 px-3 py-1.5 text-xs font-semibold text-[#0F2A24] transition-colors hover:bg-black/5 cursor-pointer"
                  >
                    Edit
                  </button>
                  {#if (c.total_bookings ?? 0) === 0}
                    <button
                      type="button"
                      onclick={() => removeCustomer(c)}
                      class="rounded-lg border border-red-200 px-3 py-1.5 text-xs font-semibold text-red-700 transition-colors hover:bg-red-50 cursor-pointer"
                    >
                      Hapus
                    </button>
                  {/if}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <div class="px-4 pb-4">
        <Pagination {meta} onPageChange={(p) => loadCustomers(p)} />
      </div>
    {/if}
  </div>
</div>

{#if showModal}
  <div class="fixed inset-0 z-[400] flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
    <div class="w-full max-w-lg rounded-2xl border border-black/10 bg-white p-6 shadow-2xl space-y-4">
      <h2 class="font-display text-2xl font-bold text-[#0F2A24]">
        {editId ? 'Edit Pelanggan' : 'Tambah Pelanggan'}
      </h2>
      <form onsubmit={save} class="space-y-3.5">
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <label for="c-name" class="mb-1 block text-xs font-semibold text-black/60">Nama / Perusahaan *</label>
            <input
              id="c-name"
              type="text"
              required
              bind:value={form.name}
              class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            />
          </div>
          <div>
            <label for="c-type" class="mb-1 block text-xs font-semibold text-black/60">Tipe</label>
            <select
              id="c-type"
              bind:value={form.type}
              class="w-full rounded-xl border border-black/15 bg-white px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            >
              <option value="individual">Individu</option>
              <option value="corporate">Korporat</option>
            </select>
          </div>
        </div>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <label for="c-phone" class="mb-1 block text-xs font-semibold text-black/60">Telepon / WhatsApp *</label>
            <input
              id="c-phone"
              type="text"
              required
              bind:value={form.phone}
              class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            />
          </div>
          <div>
            <label for="c-email" class="mb-1 block text-xs font-semibold text-black/60">Email</label>
            <input
              id="c-email"
              type="email"
              bind:value={form.email}
              class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            />
          </div>
        </div>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div>
            <label for="c-city" class="mb-1 block text-xs font-semibold text-black/60">Kota</label>
            <input
              id="c-city"
              type="text"
              bind:value={form.city}
              class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            />
          </div>
          <div>
            <label for="c-terms" class="mb-1 block text-xs font-semibold text-black/60">Termin (hari)</label>
            <input
              id="c-terms"
              type="number"
              min="0"
              bind:value={form.payment_terms_days}
              class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            />
          </div>
          <div>
            <label for="c-limit" class="mb-1 block text-xs font-semibold text-black/60">Limit Kredit (Rp)</label>
            <input
              id="c-limit"
              type="number"
              min="0"
              bind:value={form.credit_limit}
              class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            />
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
