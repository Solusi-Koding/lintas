<script lang="ts">
  import { onMount } from 'svelte';
  import { UploadCloud, Trash2 } from '@lucide/svelte';
  import { api, type CompanySetting } from '../../lib/api';
  import BrandLogo from '../../components/BrandLogo.svelte';

  let { onSettingsUpdated }: { onSettingsUpdated?: (c: CompanySetting) => void } = $props();

  let form = $state<CompanySetting | null>(null);
  let loading = $state(true);
  let saving = $state(false);
  let uploadingLogo = $state(false);
  let msg = $state('');
  let isErr = $state(false);

  onMount(async () => {
    try {
      const res = await api.get<{ settings: CompanySetting }>('/api/admin/settings');
      form = res.settings;
    } finally {
      loading = false;
    }
  });

  async function uploadLogo(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    uploadingLogo = true;
    msg = '';
    isErr = false;
    try {
      const res = await api.upload<{ settings: CompanySetting }>('/api/admin/settings/logo', file);
      form = res.settings;
      onSettingsUpdated?.(res.settings);
      msg = 'Logo kustom berhasil diunggah dan aktif.';
    } catch (err: any) {
      isErr = true;
      msg = err?.message || 'Gagal mengunggah logo.';
    } finally {
      uploadingLogo = false;
      input.value = '';
    }
  }

  async function deleteLogo() {
    uploadingLogo = true;
    msg = '';
    isErr = false;
    try {
      const res = await api.del<{ settings: CompanySetting }>('/api/admin/settings/logo');
      form = res.settings;
      onSettingsUpdated?.(res.settings);
      msg = 'Logo dikembalikan ke ikon default Lintas.';
    } catch (err: any) {
      isErr = true;
      msg = err?.message || 'Gagal menghapus logo.';
    } finally {
      uploadingLogo = false;
    }
  }

  async function toggleLogoInDocs() {
    if (!form) return;
    const next = !form.logo_in_docs;
    form.logo_in_docs = next;
    msg = '';
    isErr = false;
    saving = true;
    try {
      const res = await api.put<{ settings: CompanySetting }>('/api/admin/settings', form);
      form = res.settings;
      onSettingsUpdated?.(res.settings);
      msg = res.settings.logo_in_docs
        ? 'Logo diaktifkan pada seluruh dokumen cetak & PDF.'
        : 'Logo disembunyikan dari dokumen cetak & PDF.';
    } catch (err: any) {
      form.logo_in_docs = !next;
      isErr = true;
      msg = err?.message || 'Gagal memperbarui opsi logo dokumen.';
    } finally {
      saving = false;
    }
  }

  async function save(e: Event) {
    e.preventDefault();
    if (!form) return;
    saving = true;
    msg = '';
    isErr = false;
    try {
      const res = await api.put<{ settings: CompanySetting }>('/api/admin/settings', form);
      form = res.settings;
      onSettingsUpdated?.(res.settings);
      msg = 'Pengaturan perusahaan berhasil disimpan.';
    } catch (err: any) {
      isErr = true;
      msg = err?.message || 'Gagal menyimpan pengaturan.';
    } finally {
      saving = false;
    }
  }
</script>

<div class="space-y-6">
  <div class="border-b border-black/8 pb-5">
    <p class="text-[11px] font-bold uppercase tracking-widest text-[#D96B27]">Konfigurasi Sistem</p>
    <h1 class="mt-1 font-display text-3xl font-bold text-[#0F2A24]">Pengaturan Operator Travel</h1>
    <p class="mt-1 text-sm text-black/55">
      Identitas perusahaan, rekening transfer, prefix kode booking, dan kebijakan pembatalan kursi.
    </p>
  </div>

  {#if loading || !form}
    <div class="rounded-2xl border border-black/8 bg-white p-8 text-center text-sm text-black/45">
      Memuat pengaturan…
    </div>
  {:else}
    <div class="rounded-2xl border border-black/8 bg-white p-6 shadow-xs space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div class="flex items-center gap-4">
          <BrandLogo size={56} logoUrl={form.logo_url || ''} />
          <div>
            <div class="font-display font-bold text-base text-[#0F2A24]">Logo &amp; Favicon Aplikasi</div>
            <div class="text-xs text-black/55">
              {form.logo_url ? 'Menggunakan logo kustom yang diunggah.' : 'Menggunakan logo & favicon default Lintas Eksekutif.'}
            </div>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <label class="px-4 py-2 rounded-xl bg-[#0F2A24] hover:bg-[#143D33] text-white text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer">
            <UploadCloud class="w-4 h-4 text-[#E5A93C]" />
            <span>{uploadingLogo ? 'Memproses…' : 'Upload Logo Baru'}</span>
            <input type="file" accept="image/png,image/jpeg,image/webp,image/svg+xml" class="hidden" onchange={uploadLogo} />
          </label>
          {#if form.logo_url}
            <button
              type="button"
              disabled={uploadingLogo}
              onclick={deleteLogo}
              class="px-3.5 py-2 rounded-xl border border-red-200 text-red-700 hover:bg-red-50 text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer"
            >
              <Trash2 class="w-4 h-4" /> Hapus (Pakai Default)
            </button>
          {/if}
        </div>
      </div>

      <div class="pt-3 border-t border-black/8 flex flex-wrap items-center justify-between gap-3">
        <label class="inline-flex items-start gap-2.5 cursor-pointer select-none">
          <input
            type="checkbox"
            checked={Boolean(form.logo_in_docs)}
            disabled={saving}
            onchange={toggleLogoInDocs}
            class="mt-0.5 h-4 w-4 rounded border-black/25 text-[#0F2A24] focus:ring-[#0F2A24]"
          />
          <span>
            <span class="block text-xs font-bold text-[#0F2A24]">Terapkan logo di semua dokumen cetak &amp; PDF</span>
            <span class="block text-[11px] text-black/55">
              Tampilkan logo (upload PNG/JPG disarankan untuk PDF, atau ikon default) di kop Boarding Pass, Manifest, Invoice, &amp; Laporan.
            </span>
          </span>
        </label>
      </div>
    </div>

    <form onsubmit={save} class="rounded-2xl border border-black/8 bg-white p-6 shadow-xs space-y-5">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label for="st-name" class="mb-1 block text-xs font-semibold text-black/60">Nama Perusahaan</label>
          <input
            id="st-name"
            type="text"
            required
            bind:value={form.company_name}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div>
          <label for="st-tag" class="mb-1 block text-xs font-semibold text-black/60">Tagline</label>
          <input
            id="st-tag"
            type="text"
            bind:value={form.tagline}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
      </div>

      <div>
        <label for="st-desc" class="mb-1 block text-xs font-semibold text-black/60">Deskripsi Singkat</label>
        <textarea
          id="st-desc"
          rows="2"
          bind:value={form.description}
          class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
        ></textarea>
      </div>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <div>
          <label for="st-phone" class="mb-1 block text-xs font-semibold text-black/60">Telepon</label>
          <input
            id="st-phone"
            type="text"
            bind:value={form.phone}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div>
          <label for="st-wa" class="mb-1 block text-xs font-semibold text-black/60">WhatsApp</label>
          <input
            id="st-wa"
            type="text"
            bind:value={form.whatsapp}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div>
          <label for="st-email" class="mb-1 block text-xs font-semibold text-black/60">Email</label>
          <input
            id="st-email"
            type="email"
            bind:value={form.email}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
      </div>

      <div class="grid grid-cols-1 gap-4 border-t border-black/8 pt-5 sm:grid-cols-3">
        <div>
          <label for="st-bank" class="mb-1 block text-xs font-semibold text-black/60">Nama Bank</label>
          <input
            id="st-bank"
            type="text"
            bind:value={form.bank_name}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div>
          <label for="st-rek" class="mb-1 block text-xs font-semibold text-black/60">No. Rekening</label>
          <input
            id="st-rek"
            type="text"
            bind:value={form.bank_account_number}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 font-mono text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div>
          <label for="st-holder" class="mb-1 block text-xs font-semibold text-black/60">Atas Nama</label>
          <input
            id="st-holder"
            type="text"
            bind:value={form.bank_account_holder}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
      </div>

      <div class="grid grid-cols-2 gap-4 border-t border-black/8 pt-5 sm:grid-cols-4">
        <div>
          <label for="st-bp" class="mb-1 block text-xs font-semibold text-black/60">Prefix Booking</label>
          <input
            id="st-bp"
            type="text"
            required
            bind:value={form.booking_prefix}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 font-mono text-sm uppercase outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div>
          <label for="st-ip" class="mb-1 block text-xs font-semibold text-black/60">Prefix Invoice</label>
          <input
            id="st-ip"
            type="text"
            required
            bind:value={form.invoice_prefix}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 font-mono text-sm uppercase outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div>
          <label for="st-ch" class="mb-1 block text-xs font-semibold text-black/60">Batas Batal (Jam)</label>
          <input
            id="st-ch"
            type="number"
            min="1"
            bind:value={form.cancellation_hours}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div>
          <label for="st-sh" class="mb-1 block text-xs font-semibold text-black/60">Hold Kursi (Mnt)</label>
          <input
            id="st-sh"
            type="number"
            min="5"
            bind:value={form.seat_hold_minutes}
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
      </div>

      {#if msg}
        <p class={`rounded-xl px-4 py-2.5 text-xs font-semibold ${isErr ? 'bg-red-50 text-red-700' : 'bg-emerald-50 text-emerald-800'}`}>
          {msg}
        </p>
      {/if}

      <div class="flex justify-end border-t border-black/8 pt-4">
        <button
          type="submit"
          disabled={saving}
          class="rounded-xl bg-[#0F2A24] px-6 py-2.5 text-xs font-semibold text-white transition-colors hover:bg-[#19453B] disabled:opacity-50 cursor-pointer"
        >
          {saving ? 'Menyimpan…' : 'Simpan Pengaturan'}
        </button>
      </div>
    </form>
  {/if}
</div>
