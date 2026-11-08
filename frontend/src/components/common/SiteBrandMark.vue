<template>
  <img
    class="site-brand-mark"
    :class="{ 'site-brand-mark-default': !siteLogo }"
    :src="siteLogo || '/dsh-desktop-mark.svg'"
    alt=""
    width="32"
    height="32"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '@/stores/app'
import { sanitizeUrl } from '@/utils/url'

const appStore = useAppStore()
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', {
  allowRelative: true,
  allowDataUrl: true,
}))
</script>

<style scoped>
.site-brand-mark { object-fit: contain; }
html:not(.dark) .site-brand-mark-default { filter: brightness(0); }
</style>
