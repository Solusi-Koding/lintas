<script lang="ts">
  let { size = 40, logoUrl = '' }: { size?: number; logoUrl?: string } = $props();
</script>

{#if logoUrl}
  <img
    src={logoUrl}
    alt="Logo Lintas Eksekutif"
    width={size}
    height={size}
    style={`width:${size}px;height:${size}px`}
    class="rounded-xl object-contain shrink-0 bg-white/95 p-0.5"
  />
{:else}
  <svg width={size} height={size} viewBox="0 0 64 64" fill="none" aria-hidden="true" class="shrink-0">
    <rect width="64" height="64" rx="16" fill="#0C2922" />
    <rect x="3" y="3" width="58" height="58" rx="13" stroke="#E5A93C" stroke-opacity="0.4" stroke-width="1.5" />
    <path d="M16 18L30 32L16 46H25L39 32L25 18H16Z" fill="#FAF8F4" />
    <path d="M31 18L45 32L31 46H40L52 34V30L40 18H31Z" fill="#E5A93C" />
    <rect x="16" y="48" width="32" height="3.2" rx="1.6" fill="#C8832B" />
  </svg>
{/if}
