<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type PageMeta, type Pool, type User } from '../../lib/api';
  import Pagination from '../../components/Pagination.svelte';

  let users = $state<User[]>([]);
  let pools = $state<Pool[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 15, total: 0, last_page: 1 });
  let loading = $state(true);
  let actionErr = $state('');

  let showModal = $state(false);
  let editId = $state<number | null>(null);
  let form = $state({
    name: '',
    email: '',
    role: 'operator',
    pool_id: '',
    password: '',
  });
  let err = $state('');

  onMount(async () => {
    const pRes = await api.get<{ pools: Pool[] }>('/api/admin/pools');
    pools = pRes.pools || [];
    await loadUsers(1);
  });

  async function loadUsers(page = 1) {
    loading = true;
    try {
      const res = await api.get<{ users: User[]; meta: PageMeta }>(`/api/admin/users?page=${page}&per_page=15`);
      users = res.users || [];
      meta = res.meta;
    } finally {
      loading = false;
    }
  }

  function openNew() {
    editId = null;
    form = { name: '', email: '', role: 'operator', pool_id: '', password: '' };
    err = '';
    showModal = true;
  }

  function openEdit(u: User) {
    editId = u.id;
    form = {
      name: u.name,
      email: u.email,
      role: u.role,
      pool_id: u.pool_id ? String(u.pool_id) : '',
      password: '',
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
        pool_id: form.pool_id ? Number(form.pool_id) : null,
      };
      if (editId) {
        await api.put(`/api/admin/users/${editId}`, payload);
      } else {
        await api.post('/api/admin/users', payload);
      }
      showModal = false;
      await loadUsers(meta.page);
    } catch (e2: any) {
      err = e2?.message || 'Gagal menyimpan pengguna.';
    }
  }

  async function removeUser(u: User) {
    actionErr = '';
    if (!confirm(`Hapus akun staf ${u.name} (${u.email})?`)) return;
    try {
      await api.del(`/api/admin/users/${u.id}`);
      await loadUsers(meta.page);
    } catch (e2: any) {
      actionErr = e2?.message || 'Gagal menghapus pengguna.';
    }
  }

  const ROLE_BADGE: Record<string, string> = {
    admin: 'bg-[#0F2A24]/10 text-[#0F2A24]',
    finance: 'bg-amber-100 text-amber-800',
    operator: 'bg-emerald-100 text-emerald-800',
  };
</script>

<div class="space-y-6">
  <div class="flex flex-col gap-4 border-b border-black/8 pb-5 sm:flex-row sm:items-end sm:justify-between">
    <div>
      <p class="text-[11px] font-bold uppercase tracking-widest text-[#D96B27]">Kontrol Akses</p>
      <h1 class="mt-1 font-display text-3xl font-bold text-[#0F2A24]">Staf &amp; Hak Akses</h1>
      <p class="mt-1 text-sm text-black/55">Kelola akun admin, keuangan, dan petugas loket pool.</p>
    </div>
    <button
      type="button"
      onclick={openNew}
      class="rounded-xl bg-[#0F2A24] px-4 py-2.5 text-xs font-semibold text-white transition-colors hover:bg-[#19453B] cursor-pointer"
    >
      + Tambah Staf
    </button>
  </div>

  {#if actionErr}
    <div class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs font-medium text-red-700">
      {actionErr}
    </div>
  {/if}

  <div class="overflow-hidden rounded-2xl border border-black/8 bg-white shadow-xs">
    {#if loading}
      <div class="p-8 text-center text-sm text-black/45">Memuat daftar staf…</div>
    {:else if users.length === 0}
      <div class="p-8 text-center text-sm text-black/45">Belum ada staf terdaftar.</div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full border-collapse text-left text-sm">
          <thead>
            <tr class="border-b border-black/8 bg-[#FAF8F4] text-[11px] font-bold uppercase tracking-wider text-black/50">
              <th class="px-4 py-3">Nama</th>
              <th class="px-4 py-3">Email</th>
              <th class="px-4 py-3">Role</th>
              <th class="px-4 py-3">Penempatan Pool</th>
              <th class="px-4 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-black/6">
            {#each users as u}
              <tr class="transition-colors hover:bg-[#FAF8F4]/70">
                <td class="px-4 py-3.5 font-semibold text-[#0F2A24]">{u.name}</td>
                <td class="px-4 py-3.5 font-mono text-xs text-black/70">{u.email}</td>
                <td class="px-4 py-3.5">
                  <span class={`inline-block rounded-md px-2.5 py-0.5 text-[11px] font-bold uppercase ${ROLE_BADGE[u.role] || 'bg-stone-100 text-stone-700'}`}>
                    {u.role}
                  </span>
                </td>
                <td class="px-4 py-3.5 text-xs text-black/55">{u.pool_name || 'Kantor Pusat'}</td>
                <td class="px-4 py-3.5 text-right space-x-1.5 whitespace-nowrap">
                  <button
                    type="button"
                    onclick={() => openEdit(u)}
                    class="rounded-lg border border-black/15 px-3 py-1.5 text-xs font-semibold text-[#0F2A24] transition-colors hover:bg-black/5 cursor-pointer"
                  >
                    Edit
                  </button>
                  <button
                    type="button"
                    onclick={() => removeUser(u)}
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
        <Pagination {meta} onPageChange={(p) => loadUsers(p)} />
      </div>
    {/if}
  </div>
</div>

{#if showModal}
  <div class="fixed inset-0 z-[400] flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
    <div class="w-full max-w-md rounded-2xl border border-black/10 bg-white p-6 shadow-2xl space-y-4">
      <h2 class="font-display text-2xl font-bold text-[#0F2A24]">
        {editId ? 'Edit Staf' : 'Tambah Staf Baru'}
      </h2>
      <form onsubmit={save} class="space-y-3.5">
        <div>
          <label for="u-name" class="mb-1 block text-xs font-semibold text-black/60">Nama lengkap *</label>
          <input
            id="u-name"
            type="text"
            required
            bind:value={form.name}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div>
          <label for="u-email" class="mb-1 block text-xs font-semibold text-black/60">Email *</label>
          <input
            id="u-email"
            type="email"
            required
            bind:value={form.email}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="u-role" class="mb-1 block text-xs font-semibold text-black/60">Role</label>
            <select
              id="u-role"
              bind:value={form.role}
              class="w-full rounded-xl border border-black/15 bg-white px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            >
              <option value="admin">Admin</option>
              <option value="finance">Finance</option>
              <option value="operator">Operator Loket</option>
            </select>
          </div>
          <div>
            <label for="u-pool" class="mb-1 block text-xs font-semibold text-black/60">Pool</label>
            <select
              id="u-pool"
              bind:value={form.pool_id}
              class="w-full rounded-xl border border-black/15 bg-white px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            >
              <option value="">Kantor Pusat</option>
              {#each pools as p}
                <option value={String(p.id)}>{p.name}</option>
              {/each}
            </select>
          </div>
        </div>
        <div>
          <label for="u-pass" class="mb-1 block text-xs font-semibold text-black/60">
            Kata sandi {editId ? '(kosongkan jika tidak diubah)' : '*'}
          </label>
          <input
            id="u-pass"
            type="password"
            required={!editId}
            bind:value={form.password}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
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
