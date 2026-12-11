<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Trash2, MapPin, Phone } from '@lucide/svelte';
  import { api, type FleetClass, type Pool, type RouteItem } from '../../lib/api';
  import { formatDuration, formatIDR } from '../../lib/format';

  let { userRole = 'admin' }: { userRole?: string } = $props();
  const isAdmin = $derived(userRole === 'admin');

  let tab = $state<'routes' | 'pools'>('routes');
  let pools = $state<Pool[]>([]);
  let routes = $state<RouteItem[]>([]);
  let fleetClasses = $state<FleetClass[]>([]);
  let loading = $state(true);

  let showRouteModal = $state(false);
  let editRouteId = $state<number | null>(null);
  let routeForm = $state({
    origin_pool_id: '',
    destination_pool_id: '',
    fleet_class_id: '',
    base_price: 150000,
    duration_minutes: 180,
    distance_km: 150,
    boarding_gate: 'Peron 1',
    is_active: true,
  });
  let routeErr = $state('');

  let showPoolModal = $state(false);
  let editPoolId = $state<number | null>(null);
  let poolForm = $state({
    code: '',
    name: '',
    city: '',
    province: '',
    address: '',
    phone: '',
    facilities: '',
    is_hub: false,
    is_active: true,
  });
  let poolErr = $state('');

  onMount(loadAll);

  async function loadAll() {
    loading = true;
    try {
      const [p, r, fc] = await Promise.all([
        api.get<{ pools: Pool[] }>('/api/admin/pools'),
        api.get<{ routes: RouteItem[] }>('/api/admin/routes'),
        api.get<{ fleet_classes: FleetClass[] }>('/api/admin/fleet-classes'),
      ]);
      pools = p.pools || [];
      routes = r.routes || [];
      fleetClasses = fc.fleet_classes || [];
    } finally {
      loading = false;
    }
  }

  function openNewRoute() {
    editRouteId = null;
    routeForm = {
      origin_pool_id: pools[0] ? String(pools[0].id) : '',
      destination_pool_id: pools[1] ? String(pools[1].id) : '',
      fleet_class_id: fleetClasses[0] ? String(fleetClasses[0].id) : '',
      base_price: 150000,
      duration_minutes: 180,
      distance_km: 150,
      boarding_gate: 'Peron 1',
      is_active: true,
    };
    routeErr = '';
    showRouteModal = true;
  }

  function openEditRoute(rt: RouteItem) {
    editRouteId = rt.id;
    routeForm = {
      origin_pool_id: String(rt.origin_pool_id),
      destination_pool_id: String(rt.destination_pool_id),
      fleet_class_id: String(rt.fleet_class_id),
      base_price: rt.base_price,
      duration_minutes: rt.duration_minutes,
      distance_km: rt.distance_km,
      boarding_gate: rt.boarding_gate,
      is_active: rt.is_active,
    };
    routeErr = '';
    showRouteModal = true;
  }

  async function saveRoute(e: Event) {
    e.preventDefault();
    routeErr = '';
    try {
      const payload = {
        ...routeForm,
        origin_pool_id: Number(routeForm.origin_pool_id),
        destination_pool_id: Number(routeForm.destination_pool_id),
        fleet_class_id: Number(routeForm.fleet_class_id),
        base_price: Number(routeForm.base_price),
        duration_minutes: Number(routeForm.duration_minutes),
        distance_km: Number(routeForm.distance_km),
      };
      if (editRouteId) {
        await api.put(`/api/admin/routes/${editRouteId}`, payload);
      } else {
        await api.post('/api/admin/routes', payload);
      }
      showRouteModal = false;
      await loadAll();
    } catch (err: any) {
      routeErr = err?.message || 'Gagal menyimpan rute.';
    }
  }

  async function deleteRoute(id: number) {
    try {
      await api.del(`/api/admin/routes/${id}`);
      await loadAll();
    } catch (err: any) {
      alert(err?.message || 'Rute tidak dapat dihapus.');
    }
  }

  function openNewPool() {
    editPoolId = null;
    poolForm = {
      code: '',
      name: '',
      city: '',
      province: '',
      address: '',
      phone: '',
      facilities: 'Lounge AC, Wi-Fi, Mushola',
      is_hub: false,
      is_active: true,
    };
    poolErr = '';
    showPoolModal = true;
  }

  function openEditPool(p: Pool) {
    editPoolId = p.id;
    poolForm = {
      code: p.code,
      name: p.name,
      city: p.city,
      province: p.province,
      address: p.address,
      phone: p.phone,
      facilities: p.facilities,
      is_hub: p.is_hub,
      is_active: p.is_active,
    };
    poolErr = '';
    showPoolModal = true;
  }

  async function savePool(e: Event) {
    e.preventDefault();
    poolErr = '';
    try {
      if (editPoolId) {
        await api.put(`/api/admin/pools/${editPoolId}`, poolForm);
      } else {
        await api.post('/api/admin/pools', poolForm);
      }
      showPoolModal = false;
      await loadAll();
    } catch (err: any) {
      poolErr = err?.message || 'Gagal menyimpan pool.';
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#D96B27]">Jaringan &amp; Tarif</div>
      <h1 class="text-2xl sm:text-3xl font-bold text-[#0F2A24] mt-0.5">Pool, Rute &amp; Tarif Dasar</h1>
    </div>
    {#if isAdmin}
      <div>
        {#if tab === 'routes'}
          <button type="button" onclick={openNewRoute} class="inline-flex items-center gap-1.5 rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-white px-4 py-2 text-sm font-semibold cursor-pointer">
            <Plus class="w-4 h-4" /> Tambah Rute
          </button>
        {:else}
          <button type="button" onclick={openNewPool} class="inline-flex items-center gap-1.5 rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-white px-4 py-2 text-sm font-semibold cursor-pointer">
            <Plus class="w-4 h-4" /> Tambah Pool
          </button>
        {/if}
      </div>
    {/if}
  </div>

  <div class="inline-flex rounded-xl bg-white border border-[#DFDBD2] p-1 gap-1">
    <button
      type="button"
      onclick={() => (tab = 'routes')}
      class="px-4 py-2 rounded-lg text-xs font-semibold cursor-pointer transition-colors {tab === 'routes' ? 'bg-[#0F2A24] text-white' : 'text-[#445B55]'}"
    >
      Rute &amp; Tarif ({routes.length})
    </button>
    <button
      type="button"
      onclick={() => (tab = 'pools')}
      class="px-4 py-2 rounded-lg text-xs font-semibold cursor-pointer transition-colors {tab === 'pools' ? 'bg-[#0F2A24] text-white' : 'text-[#445B55]'}"
    >
      Jaringan Pool ({pools.length})
    </button>
  </div>

  {#if loading}
    <div class="rounded-2xl border border-[#DFDBD2] bg-white p-8 text-sm text-[#445B55]">Memuat data…</div>
  {:else if tab === 'routes'}
    <div class="rounded-2xl border border-[#DFDBD2] bg-white overflow-hidden shadow-xs overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-[#FAF8F4] text-[11px] font-mono text-[#445B55] uppercase border-b border-[#DFDBD2]">
          <tr>
            <th class="text-left px-4 py-3">Asal &rarr; Tujuan</th>
            <th class="text-left px-4 py-3">Kelas Armada</th>
            <th class="text-left px-4 py-3">Durasi &amp; Jarak</th>
            <th class="text-left px-4 py-3">Peron</th>
            <th class="text-right px-4 py-3">Harga Dasar</th>
            {#if isAdmin}<th class="text-right px-4 py-3">Aksi</th>{/if}
          </tr>
        </thead>
        <tbody class="divide-y divide-[#EFECE5]">
          {#each routes as rt}
            <tr class="hover:bg-[#FAF8F4]/70">
              <td class="px-4 py-3.5 font-bold text-[#0F2A24]">
                {rt.origin_city} ({rt.origin_pool_code}) &rarr; {rt.destination_city} ({rt.destination_pool_code})
              </td>
              <td class="px-4 py-3.5 text-xs">{rt.fleet_class_name}</td>
              <td class="px-4 py-3.5 font-mono text-xs text-[#445B55] tabular-nums">
                {formatDuration(rt.duration_minutes)} &bull; {rt.distance_km} km
              </td>
              <td class="px-4 py-3.5 text-xs">{rt.boarding_gate}</td>
              <td class="px-4 py-3.5 text-right font-mono font-bold text-[#0F2A24] tabular-nums">{formatIDR(rt.base_price)}</td>
              {#if isAdmin}
                <td class="px-4 py-3.5 text-right space-x-1.5 whitespace-nowrap">
                  <button type="button" onclick={() => openEditRoute(rt)} class="rounded-xl border border-[#DFDBD2] px-2.5 py-1 text-xs font-semibold cursor-pointer">
                    Edit
                  </button>
                  <button type="button" onclick={() => deleteRoute(rt.id)} class="rounded-xl border border-rose-200 text-rose-700 px-2 py-1 text-xs cursor-pointer" title="Hapus">
                    <Trash2 class="w-3.5 h-3.5 inline" />
                  </button>
                </td>
              {/if}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {:else}
    <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
      {#each pools as p}
        <div class="rounded-2xl border border-[#DFDBD2] bg-white p-5 space-y-3 shadow-xs flex flex-col justify-between">
          <div>
            <div class="flex items-start justify-between gap-2">
              <div>
                <h3 class="font-bold text-base text-[#0F2A24]">{p.name}</h3>
                <p class="text-xs text-[#445B55]">{p.city}, {p.province}</p>
              </div>
              <span class="font-mono text-xs bg-[#0F2A24] text-white px-2.5 py-0.5 rounded-md">{p.code}</span>
            </div>
            <p class="text-xs text-[#445B55] mt-2 flex items-start gap-1.5">
              <MapPin class="w-3.5 h-3.5 text-[#D96B27] shrink-0 mt-0.5" />
              <span>{p.address}</span>
            </p>
            <p class="text-[11px] text-[#445B55] mt-2">{p.facilities}</p>
          </div>
          <div class="pt-3 flex items-center justify-between border-t border-[#EFECE5]">
            <span class="font-mono text-xs text-[#445B55] inline-flex items-center gap-1"><Phone class="w-3 h-3" /> {p.phone}</span>
            {#if isAdmin}
              <button type="button" onclick={() => openEditPool(p)} class="rounded-xl border border-[#DFDBD2] px-2.5 py-1 text-xs font-semibold cursor-pointer">
                Edit
              </button>
            {/if}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

{#if showRouteModal}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
    <div class="w-full max-w-md rounded-2xl border border-[#DFDBD2] bg-white p-6 shadow-2xl space-y-4">
      <h2 class="text-xl font-bold text-[#0F2A24]">{editRouteId ? 'Edit Rute' : 'Tambah Rute Baru'}</h2>
      <form onsubmit={saveRoute} class="space-y-3">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="r-ori" class="mb-1 block text-xs font-semibold text-[#445B55]">Pool Asal</label>
            <select id="r-ori" bind:value={routeForm.origin_pool_id} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm">
              {#each pools as p}
                <option value={String(p.id)}>{p.city} ({p.code})</option>
              {/each}
            </select>
          </div>
          <div>
            <label for="r-dst" class="mb-1 block text-xs font-semibold text-[#445B55]">Pool Tujuan</label>
            <select id="r-dst" bind:value={routeForm.destination_pool_id} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm">
              {#each pools as p}
                <option value={String(p.id)}>{p.city} ({p.code})</option>
              {/each}
            </select>
          </div>
        </div>
        <div>
          <label for="r-cls" class="mb-1 block text-xs font-semibold text-[#445B55]">Kelas Armada</label>
          <select id="r-cls" bind:value={routeForm.fleet_class_id} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm">
            {#each fleetClasses as fc}
              <option value={String(fc.id)}>{fc.name}</option>
            {/each}
          </select>
        </div>
        <div class="grid grid-cols-3 gap-3">
          <div>
            <label for="r-prc" class="mb-1 block text-xs font-semibold text-[#445B55]">Tarif (IDR)</label>
            <input id="r-prc" type="number" min="1000" required bind:value={routeForm.base_price} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
          <div>
            <label for="r-dur" class="mb-1 block text-xs font-semibold text-[#445B55]">Durasi (mnt)</label>
            <input id="r-dur" type="number" min="15" required bind:value={routeForm.duration_minutes} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
          <div>
            <label for="r-dist" class="mb-1 block text-xs font-semibold text-[#445B55]">Jarak (km)</label>
            <input id="r-dist" type="number" bind:value={routeForm.distance_km} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
        </div>
        <div>
          <label for="r-gate" class="mb-1 block text-xs font-semibold text-[#445B55]">Peron Keberangkatan</label>
          <input id="r-gate" type="text" bind:value={routeForm.boarding_gate} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
        </div>
        {#if routeErr}
          <p class="text-xs text-rose-600">{routeErr}</p>
        {/if}
        <div class="flex justify-end gap-2 pt-3 border-t border-[#EFECE5]">
          <button type="button" onclick={() => (showRouteModal = false)} class="rounded-xl border border-[#DFDBD2] px-4 py-2 text-xs font-semibold cursor-pointer">Batal</button>
          <button type="submit" class="rounded-xl bg-[#D96B27] text-white px-5 py-2 text-xs font-bold cursor-pointer">Simpan</button>
        </div>
      </form>
    </div>
  </div>
{/if}

{#if showPoolModal}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
    <div class="w-full max-w-md rounded-2xl border border-[#DFDBD2] bg-white p-6 shadow-2xl space-y-4">
      <h2 class="text-xl font-bold text-[#0F2A24]">{editPoolId ? 'Edit Pool' : 'Tambah Pool Baru'}</h2>
      <form onsubmit={savePool} class="space-y-3">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="p-code" class="mb-1 block text-xs font-semibold text-[#445B55]">Kode Pool</label>
            <input id="p-code" type="text" required bind:value={poolForm.code} placeholder="MLG-KLT" class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 font-mono text-sm" />
          </div>
          <div>
            <label for="p-name" class="mb-1 block text-xs font-semibold text-[#445B55]">Nama Pool</label>
            <input id="p-name" type="text" required bind:value={poolForm.name} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="p-city" class="mb-1 block text-xs font-semibold text-[#445B55]">Kota</label>
            <input id="p-city" type="text" required bind:value={poolForm.city} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
          <div>
            <label for="p-prov" class="mb-1 block text-xs font-semibold text-[#445B55]">Provinsi</label>
            <input id="p-prov" type="text" required bind:value={poolForm.province} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
        </div>
        <div>
          <label for="p-addr" class="mb-1 block text-xs font-semibold text-[#445B55]">Alamat Lengkap</label>
          <input id="p-addr" type="text" required bind:value={poolForm.address} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="p-phone" class="mb-1 block text-xs font-semibold text-[#445B55]">Telepon</label>
            <input id="p-phone" type="text" required bind:value={poolForm.phone} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
          <div>
            <label for="p-fac" class="mb-1 block text-xs font-semibold text-[#445B55]">Fasilitas</label>
            <input id="p-fac" type="text" bind:value={poolForm.facilities} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
        </div>
        {#if poolErr}
          <p class="text-xs text-rose-600">{poolErr}</p>
        {/if}
        <div class="flex justify-end gap-2 pt-3 border-t border-[#EFECE5]">
          <button type="button" onclick={() => (showPoolModal = false)} class="rounded-xl border border-[#DFDBD2] px-4 py-2 text-xs font-semibold cursor-pointer">Batal</button>
          <button type="submit" class="rounded-xl bg-[#D96B27] text-white px-5 py-2 text-xs font-bold cursor-pointer">Simpan</button>
        </div>
      </form>
    </div>
  </div>
{/if}
