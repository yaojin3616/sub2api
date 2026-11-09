<template>
  <Teleport to="body">
    <div class="toast-stack" aria-live="polite" aria-atomic="true">
      <TransitionGroup name="toast">
        <div v-for="toast in toasts" :key="toast.id" class="toast-card" :data-type="toast.type">
          <span class="toast-status">
            <Icon :name="toastIcons[toast.type]" size="sm" aria-hidden="true" />
          </span>
          <div class="min-w-0 flex-1 [overflow-wrap:anywhere]">
            <p v-if="toast.title" class="font-semibold">{{ toast.title }}</p>
            <p :class="{ 'toast-description': toast.title }">{{ toast.message }}</p>
          </div>
          <button
            type="button"
            class="toast-close"
            :aria-label="t('common.close')"
            @click="appStore.hideToast(toast.id)"
          >
            <Icon name="x" size="sm" aria-hidden="true" />
          </button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
const { t } = useI18n()
const toasts = computed(() => appStore.toasts)
const toastIcons = {
  success: 'checkCircle',
  error: 'xCircle',
  warning: 'exclamationTriangle',
  info: 'infoCircle'
} as const
</script>

<style scoped>
.toast-stack {
  position: fixed;
  top: 1rem;
  right: 1rem;
  z-index: 9999;
  display: grid;
  gap: 0.5rem;
  width: min(22rem, calc(100% - 2rem));
  pointer-events: none;
}

.toast-card {
  --toast-accent: var(--dsh-accent);
  display: flex;
  align-items: flex-start;
  gap: 0.625rem;
  padding: 0.625rem;
  border: 1px solid var(--dsh-line-strong);
  border-radius: 0.75rem;
  background: var(--dsh-overlay);
  color: var(--dsh-text);
  box-shadow: var(--dsh-shadow-popover);
  font-size: 0.8125rem;
  line-height: 1.25rem;
  pointer-events: auto;
}

.toast-card > div { padding-block: 0.25rem; }
.toast-card[data-type="success"] { --toast-accent: var(--dsh-success); }
.toast-card[data-type="error"] { --toast-accent: var(--dsh-danger); }
.toast-card[data-type="warning"] { --toast-accent: var(--dsh-warning); }

.toast-status,
.toast-close {
  display: grid;
  flex: none;
  width: 1.75rem;
  height: 1.75rem;
  place-items: center;
  border-radius: 0.375rem;
}

.toast-status {
  background: color-mix(in srgb, var(--toast-accent) 12%, transparent);
  color: var(--toast-accent);
}

.toast-description,
.toast-close { color: var(--dsh-muted); }
.toast-close:hover { background: var(--dsh-hover); color: var(--dsh-text); }

.toast-enter-active,
.toast-leave-active { transition: opacity 150ms ease, transform 150ms ease; }

.toast-enter-from,
.toast-leave-to { transform: translateY(-0.25rem); opacity: 0; }

@media (prefers-reduced-motion: reduce) {
  .toast-enter-active,
  .toast-leave-active { transition: none; }
}
</style>
