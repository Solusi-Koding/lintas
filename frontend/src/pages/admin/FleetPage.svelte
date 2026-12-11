<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Trash2 } from '@lucide/svelte';
  import { api, type Driver, type FleetClass, type Pool, type Vehicle } from '../../lib/api';
  import SeatMap from '../../components/SeatMap.svelte';

  let { userRole = 'admin' }: { userRole?: string } = $props();
  const isAdmin = $derived(userRole === 'admin');

  let tab = $state<'vehicles' | 'drivers' | 'classes'>('vehicles');
  let vehicles = $state<Vehicle[]>([]);
  let drivers = $state<Driver[]>([]);
  let fleetClasses = $state<FleetClass[]>([]);
  let pools = $state<Pool[]>([]);
  let loading = $state(true);

  let showVehModal = $state(false);
  let editVehId = $state<number | null>(null);
  let vehForm = $state({
    code: '',
    plate_number: '',
    model: '',
    fleet_class_id: '',
    home_pool_id: '',
    seat_capacity: 8,
    year: 2025,
    status: 'active',
    notes: '',
  });
  let vehErr = $state('');

  let showDrvModal = $state(false);
  let editDrvId = $state<number | null>(null);
  let drvForm = $state({
    code: '',
    name: '',
    phone: '',
    license_number: '',
    license_expiry: '2028-12-31',
    pool_id: '',
    status: 'active',
    notes: '',
  });
  let drvErr = $state('');

  onMount(loadAll);

  async function loadAll() {
    loading = true;
    try {
      const [v, d, fc, p] = await Promise.all([
        api.get<{ vehicles: Vehicle[] }>('/api/admin/vehicles'),
        api.get<{ drivers: Driver[] }>('/api/admin/drivers'),
        api.get<{ fleet_classes: FleetClass[] }>('/api/admin/fleet-classes'),
        api.get<{ pools: Pool[] }>('/api/admin/pools'),
      ]);
      vehicles = v.vehicles || [];
      drivers = d.drivers || [];
      fleetClasses = fc.fleet_classes || [];
      pools = p.pools || [];
    } finally {
      loading = false;
    }
  }

  function openNewVehicle() {
    editVehId = null;
    vehForm = {
      code: '',
      plate_number: '',
      model: 'Toyota Hiace Premio Luxury',
      fleet_class_id: fleetClasses[0] ? String(fleetClasses[0].id) : '',
      home_pool_id: pools[0] ? String(pools[0].id) : '',
      seat_capacity: fleetClasses[0]?.seat_capacity || 8,
      year: 2025,
      status: 'active',
      notes: '',
    };
    vehErr = '';
    showVehModal = true;
  }

  function openEditVehicle(v: Vehicle) {
    editVehId = v.id;
    vehForm = {
      code: v.code,
      plate_number: v.plate_number,
      model: v.model,
      fleet_class_id: String(v.fleet_class_id),
      home_pool_id: v.home_pool_id ? String(v.home_pool_id) : '',
      seat_capacity: v.seat_capacity,
      year: v.year,
      status: v.status,
      notes: v.notes || '',
    };
    vehErr = '';
    showVehModal = true;
  }

  async function saveVehicle(e: Event) {
    e.preventDefault();
    vehErr = '';
    try {
      const payload = {
        ...vehForm,
        fleet_class_id: Number(vehForm.fleet_class_id),
        home_pool_id: vehForm.home_pool_id ? Number(vehForm.home_pool_id) : null,
        seat_capacity: Number(vehForm.seat_capacity),
        year: Number(vehForm.year),
      };
      if (editVehId) {
        await api.put(`/api/admin/vehicles/${editVehId}`, payload);
      } else {
        await api.post('/api/admin/vehicles', payload);
      }
      showVehModal = false;
      await loadAll();
    } catch (err: any) {
      vehErr = err?.message || 'Gagal menyimpan unit armada.';
    }
  }

  async function deleteVehicle(id: number) {
    await api.del(`/api/admin/vehicles/${id}`);
    await loadAll();
  }

  function openNewDriver() {
    editDrvId = null;
    drvForm = {
      code: '',
      name: '',
      phone: '',
      license_number: '',
      license_expiry: '2028-12-31',
      pool_id: pools[0] ? String(pools[0].id) : '',
      status: 'active',
      notes: '',
    };
    drvErr = '';
    showDrvModal = true;
  }

  function openEditDriver(d: Driver) {
    editDrvId = d.id;
    drvForm = {
      code: d.code,
      name: d.name,
      phone: d.phone,
      license_number: d.license_number,
      license_expiry: d.license_expiry || '',
      pool_id: d.pool_id ? String(d.pool_id) : '',
      status: d.status,
      notes: d.notes || '',
    };
    drvErr = '';
    showDrvModal = true;
  }

  async function saveDriver(e: Event) {
    e.preventDefault();
    drvErr = '';
    try {
      const payload = {
        ...drvForm,
        pool_id: drvForm.pool_id ? Number(drvForm.pool_id) : null,
      };
      if (editDrvId) {
        await api.put(`/api/admin/drivers/${editDrvId}`, payload);
      } else {
        await api.post('/api/admin/drivers', payload);
      }
      showDrvModal = false;
      await loadAll();
    } catch (err: any) {
      drvErr = err?.message || 'Gagal menyimpan pengemudi.';
    }
  }

  async function deleteDriver(id: number) {
    await api.del(`/api/admin/drivers/${id}`);
    await loadAll();
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#D96B27]">Armada &amp; Kru</div>
      <h1 class="text-2xl sm:text-3xl font-bold text-[#0F2A24] mt-0.5">Armada, Pengemudi &amp; Kelas Kabin</h1>
    </div>
    {#if isAdmin}
      <div>
        {#if tab === 'vehicles'}
          <button type="button" onclick={openNewVehicle} class="inline-flex items-center gap-1.5 rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-white px-4 py-2 text-sm font-semibold cursor-pointer">
            <Plus class="w-4 h-4" /> Unit Armada
          </button>
        {:else if tab === 'drivers'}
          <button type="button" onclick={openNewDriver} class="inline-flex items-center gap-1.5 rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-white px-4 py-2 text-sm font-semibold cursor-pointer">
            <Plus class="w-4 h-4" /> Pengemudi
          </button>
        {/if}
      </div>
    {/if}
  </div>

  <!-- Tabs -->
  <div class="inline-flex rounded-xl bg-white border border-[#DFDBD2] p-1 gap-1">
    <button
      type="button"
      onclick={() => (tab = 'vehicles')}
      class="px-4 py-2 rounded-lg text-xs font-semibold cursor-pointer transition-colors {tab === 'vehicles' ? 'bg-[#0F2A24] text-white' : 'text-[#445B55] hover:text-[#0F2A24]'}"
    >
      Unit Armada ({vehicles.length})
    </button>
    <button
      type="button"
      onclick={() => (tab = 'drivers')}
      class="px-4 py-2 rounded-lg text-xs font-semibold cursor-pointer transition-colors {tab === 'drivers' ? 'bg-[#0F2A24] text-white' : 'text-[#445B55] hover:text-[#0F2A24]'}"
    >
      Pengemudi ({drivers.length})
    </button>
    <button
      type="button"
      onclick={() => (tab = 'classes')}
      class="px-4 py-2 rounded-lg text-xs font-semibold cursor-pointer transition-colors {tab === 'classes' ? 'bg-[#0F2A24] text-white' : 'text-[#445B55] hover:text-[#0F2A24]'}"
    >
      Kelas Kabin ({fleetClasses.length})
    </button>
  </div>

  {#if loading}
    <div class="rounded-2xl border border-[#DFDBD2] bg-white p-8 text-sm text-[#445B55]">Memuat data armada…</div>
  {:else if tab === 'vehicles'}
    <div class="rounded-2xl border border-[#DFDBD2] bg-white overflow-hidden shadow-xs overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-[#FAF8F4] text-[11px] font-mono text-[#445B55] uppercase border-b border-[#DFDBD2]">
          <tr>
            <th class="text-left px-4 py-3">Kode Unit</th>
            <th class="text-left px-4 py-3">Plat Nomor</th>
            <th class="text-left px-4 py-3">Model &amp; Tahun</th>
            <th class="text-left px-4 py-3">Kelas Kabin</th>
            <th class="text-left px-4 py-3">Home Pool</th>
            <th class="text-left px-4 py-3">Status</th>
            {#if isAdmin}<th class="text-right px-4 py-3">Aksi</th>{/if}
          </tr>
        </thead>
        <tbody class="divide-y divide-[#EFECE5]">
          {#each vehicles as v}
            <tr class="hover:bg-[#FAF8F4]/70">
              <td class="px-4 py-3.5 font-mono text-xs font-bold text-[#0F2A24]">{v.code}</td>
              <td class="px-4 py-3.5 font-mono text-xs font-semibold">{v.plate_number}</td>
              <td class="px-4 py-3.5 font-medium">{v.model} ({v.year})</td>
              <td class="px-4 py-3.5 text-xs">{v.fleet_class_name} ({v.seat_capacity} kursi)</td>
              <td class="px-4 py-3.5 text-xs text-[#445B55]">{v.home_pool_name}</td>
              <td class="px-4 py-3.5"><span class="px-2.5 py-0.5 rounded-full text-xs font-semibold border border-[#DFDBD2] bg-[#FAF8F4] capitalize">{v.status}</span></td>
              {#if isAdmin}
                <td class="px-4 py-3.5 text-right space-x-1.5 whitespace-nowrap">
                  <button type="button" onclick={() => openEditVehicle(v)} class="rounded-xl border border-[#DFDBD2] px-2.5 py-1 text-xs font-semibold cursor-pointer">
                    Edit
                  </button>
                  <button type="button" onclick={() => deleteVehicle(v.id)} class="rounded-xl border border-rose-200 text-rose-700 px-2 py-1 text-xs cursor-pointer" title="Hapus">
                    <Trash2 class="w-3.5 h-3.5 inline" />
                  </button>
                </td>
              {/if}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {:else if tab === 'drivers'}
    <div class="rounded-2xl border border-[#DFDBD2] bg-white overflow-hidden shadow-xs overflow-x-auto">
      <table class="w-full text-sm">
        <thead class="bg-[#FAF8F4] text-[11px] font-mono text-[#445B55] uppercase border-b border-[#DFDBD2]">
          <tr>
            <th class="text-left px-4 py-3">Kode</th>
            <th class="text-left px-4 py-3">Nama Pengemudi</th>
            <th class="text-left px-4 py-3">Telepon</th>
            <th class="text-left px-4 py-3">Nomor SIM</th>
            <th class="text-left px-4 py-3">Pool Basis</th>
            <th class="text-left px-4 py-3">Status</th>
            {#if isAdmin}<th class="text-right px-4 py-3">Aksi</th>{/if}
          </tr>
        </thead>
        <tbody class="divide-y divide-[#EFECE5]">
          {#each drivers as d}
            <tr class="hover:bg-[#FAF8F4]/70">
              <td class="px-4 py-3.5 font-mono text-xs font-bold text-[#0F2A24]">{d.code}</td>
              <td class="px-4 py-3.5 font-bold">{d.name}</td>
              <td class="px-4 py-3.5 text-xs font-mono">{d.phone}</td>
              <td class="px-4 py-3.5 font-mono text-xs">{d.license_number} (s.d. {d.license_expiry})</td>
              <td class="px-4 py-3.5 text-xs text-[#445B55]">{d.pool_name}</td>
              <td class="px-4 py-3.5"><span class="px-2.5 py-0.5 rounded-full text-xs font-semibold border border-[#DFDBD2] bg-[#FAF8F4] capitalize">{d.status}</span></td>
              {#if isAdmin}
                <td class="px-4 py-3.5 text-right space-x-1.5 whitespace-nowrap">
                  <button type="button" onclick={() => openEditDriver(d)} class="rounded-xl border border-[#DFDBD2] px-2.5 py-1 text-xs font-semibold cursor-pointer">
                    Edit
                  </button>
                  <button type="button" onclick={() => deleteDriver(d.id)} class="rounded-xl border border-rose-200 text-rose-700 px-2 py-1 text-xs cursor-pointer" title="Hapus">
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
    <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
      {#each fleetClasses as fc}
        <div class="rounded-2xl border border-[#DFDBD2] bg-white p-5 space-y-3 shadow-xs">
          <div class="flex items-baseline justify-between">
            <h3 class="font-bold text-lg text-[#0F2A24]">{fc.name}</h3>
            <span class="font-mono text-xs bg-[#0F2A24] text-white px-2.5 py-0.5 rounded-md">{fc.code}</span>
          </div>
          <p class="text-xs text-[#D96B27] font-bold">{fc.seat_capacity} kursi penumpang</p>
          <p class="text-sm text-[#445B55]">{fc.description}</p>
          <SeatMap seatLayoutJson={fc.seat_layout} compact={true} />
          <p class="text-xs text-[#445B55] pt-2 border-t border-[#EFECE5]">{fc.amenities}</p>
        </div>
      {/each}
    </div>
  {/if}
</div>

<!-- Vehicle Modal -->
{#if showVehModal}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
    <div class="w-full max-w-md rounded-2xl border border-[#DFDBD2] bg-white p-6 shadow-2xl space-y-4">
      <h2 class="text-xl font-bold text-[#0F2A24]">{editVehId ? 'Edit Unit Armada' : 'Tambah Unit Armada'}</h2>
      <form onsubmit={saveVehicle} class="space-y-3">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="v-code" class="mb-1 block text-xs font-semibold text-[#445B55]">Kode Unit</label>
            <input id="v-code" type="text" required bind:value={vehForm.code} placeholder="LNT-07" class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 font-mono text-sm" />
          </div>
          <div>
            <label for="v-plate" class="mb-1 block text-xs font-semibold text-[#445B55]">Plat Nomor</label>
            <input id="v-plate" type="text" required bind:value={vehForm.plate_number} placeholder="B 7700 LNT" class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 font-mono text-sm" />
          </div>
        </div>
        <div>
          <label for="v-model" class="mb-1 block text-xs font-semibold text-[#445B55]">Model Kendaraan</label>
          <input id="v-model" type="text" required bind:value={vehForm.model} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="v-class" class="mb-1 block text-xs font-semibold text-[#445B55]">Kelas Kabin</label>
            <select id="v-class" bind:value={vehForm.fleet_class_id} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm">
              {#each fleetClasses as fc}
                <option value={String(fc.id)}>{fc.name}</option>
              {/each}
            </select>
          </div>
          <div>
            <label for="v-pool" class="mb-1 block text-xs font-semibold text-[#445B55]">Home Pool</label>
            <select id="v-pool" bind:value={vehForm.home_pool_id} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm">
              <option value="">-- Tidak ada --</option>
              {#each pools as p}
                <option value={String(p.id)}>{p.name}</option>
              {/each}
            </select>
          </div>
        </div>
        <div class="grid grid-cols-3 gap-3">
          <div>
            <label for="v-cap" class="mb-1 block text-xs font-semibold text-[#445B55]">Kursi</label>
            <input id="v-cap" type="number" bind:value={vehForm.seat_capacity} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
          <div>
            <label for="v-yr" class="mb-1 block text-xs font-semibold text-[#445B55]">Tahun</label>
            <input id="v-yr" type="number" bind:value={vehForm.year} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
          <div>
            <label for="v-st" class="mb-1 block text-xs font-semibold text-[#445B55]">Status</label>
            <select id="v-st" bind:value={vehForm.status} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm">
              <option value="active">Aktif</option>
              <option value="maintenance">Servis</option>
              <option value="inactive">Nonaktif</option>
            </select>
          </div>
        </div>
        {#if vehErr}
          <p class="text-xs text-rose-600">{vehErr}</p>
        {/if}
        <div class="flex justify-end gap-2 pt-3 border-t border-[#EFECE5]">
          <button type="button" onclick={() => (showVehModal = false)} class="rounded-xl border border-[#DFDBD2] px-4 py-2 text-xs font-semibold cursor-pointer">Batal</button>
          <button type="submit" class="rounded-xl bg-[#D96B27] text-white px-5 py-2 text-xs font-bold cursor-pointer">Simpan</button>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Driver Modal -->
{#if showDrvModal}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
    <div class="w-full max-w-md rounded-2xl border border-[#DFDBD2] bg-white p-6 shadow-2xl space-y-4">
      <h2 class="text-xl font-bold text-[#0F2A24]">{editDrvId ? 'Edit Pengemudi' : 'Tambah Pengemudi'}</h2>
      <form onsubmit={saveDriver} class="space-y-3">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="d-code" class="mb-1 block text-xs font-semibold text-[#445B55]">Kode</label>
            <input id="d-code" type="text" required bind:value={drvForm.code} placeholder="DRV-06" class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 font-mono text-sm" />
          </div>
          <div>
            <label for="d-name" class="mb-1 block text-xs font-semibold text-[#445B55]">Nama Lengkap</label>
            <input id="d-name" type="text" required bind:value={drvForm.name} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="d-phone" class="mb-1 block text-xs font-semibold text-[#445B55]">Telepon</label>
            <input id="d-phone" type="text" required bind:value={drvForm.phone} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
          <div>
            <label for="d-pool" class="mb-1 block text-xs font-semibold text-[#445B55]">Pool Basis</label>
            <select id="d-pool" bind:value={drvForm.pool_id} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm">
              <option value="">-- Tidak ada --</option>
              {#each pools as p}
                <option value={String(p.id)}>{p.name}</option>
              {/each}
            </select>
          </div>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="d-sim" class="mb-1 block text-xs font-semibold text-[#445B55]">Nomor SIM</label>
            <input id="d-sim" type="text" required bind:value={drvForm.license_number} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 font-mono text-sm" />
          </div>
          <div>
            <label for="d-exp" class="mb-1 block text-xs font-semibold text-[#445B55]">Berlaku SIM</label>
            <input id="d-exp" type="date" bind:value={drvForm.license_expiry} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm" />
          </div>
        </div>
        <div>
          <label for="d-st" class="mb-1 block text-xs font-semibold text-[#445B55]">Status</label>
          <select id="d-st" bind:value={drvForm.status} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2 text-sm">
            <option value="active">Aktif</option>
            <option value="off_duty">Libur</option>
            <option value="inactive">Nonaktif</option>
          </select>
        </div>
        {#if drvErr}
          <p class="text-xs text-rose-600">{drvErr}</p>
        {/if}
        <div class="flex justify-end gap-2 pt-3 border-t border-[#EFECE5]">
          <button type="button" onclick={() => (showDrvModal = false)} class="rounded-xl border border-[#DFDBD2] px-4 py-2 text-xs font-semibold cursor-pointer">Batal</button>
          <button type="submit" class="rounded-xl bg-[#D96B27] text-white px-5 py-2 text-xs font-bold cursor-pointer">Simpan</button>
        </div>
      </form>
    </div>
  </div>
{/if}
