<template>
  <div class="token-surface token-landing" :class="{ 'token-landing--light': !isDark }">
    <header class="landing-header">
      <nav class="landing-container landing-nav" :aria-label="copy.navigation">
        <div class="landing-brand">
          <SiteBrandMark alt="" width="32" height="32" />
          <span>{{ siteName }}</span>
        </div>
        <div class="landing-nav-actions">
          <router-link v-if="showModelPlaza" class="landing-nav-link" to="/model-plaza">{{ copy.modelPlaza }}</router-link>
          <a v-if="docUrl" class="landing-nav-link" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ copy.docs }}</a>
          <span class="landing-nav-separator" aria-hidden="true"></span>
          <div class="landing-locale">
            <slot name="locale-switcher" />
          </div>
          <button class="landing-icon-button" type="button" :aria-label="isDark ? copy.switchToLight : copy.switchToDark" :title="isDark ? copy.switchToLight : copy.switchToDark" @click="emit('toggleTheme')">
            <svg v-if="isDark" viewBox="0 0 24 24" fill="none" aria-hidden="true"><circle cx="12" cy="12" r="4" stroke="currentColor" stroke-width="1.4"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/></svg>
            <svg v-else viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M20.5 14A8.7 8.7 0 0 1 10 3.5 8.8 8.8 0 1 0 20.5 14Z" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"/></svg>
          </button>
          <router-link class="landing-nav-login" :to="entryPath">
            <span v-if="dashboardPath && userInitial" class="landing-avatar" aria-hidden="true">{{ userInitial }}</span>
            {{ dashboardPath ? copy.dashboard : copy.login }}
          </router-link>
        </div>
      </nav>
    </header>

    <main>
      <section class="landing-hero" aria-labelledby="landing-title">
        <div class="landing-hero-glow" aria-hidden="true"></div>
        <div class="landing-container landing-hero-grid">
          <div class="landing-hero-copy">
            <p class="landing-eyebrow"><span></span>{{ siteName }} <span class="landing-eyebrow-divider">/</span> DSH ECOSYSTEM</p>
            <h1 id="landing-title"><template v-if="language === 'zh'"><span>一个密钥，</span><span>畅用多个 AI 模型</span></template><template v-else>{{ copy.heroSubtitle }}</template></h1>
            <p class="landing-subtitle">{{ siteSubtitle }}</p>
            <div class="landing-hero-actions">
              <router-link class="landing-button landing-button-primary" :to="entryPath">
                {{ dashboardPath ? copy.goToDashboard : copy.getStarted }}
                <span aria-hidden="true">↗</span>
              </router-link>
              <a v-if="docUrl" class="landing-button landing-button-secondary" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ copy.viewDocs }}<svg viewBox="0 0 20 20" fill="none" aria-hidden="true"><path d="M4 4h8l4 4v8H4V4Zm8 0v4h4M7 11h6m-6 2.5h4" stroke="currentColor" stroke-width="1.2" stroke-linejoin="round"/></svg></a>
            </div>
            <ul class="landing-tags" :aria-label="copy.capabilities">
              <li v-for="(tag, index) in copy.tags" :key="tag"><span class="landing-tag-mark" aria-hidden="true">{{ ['⇄', '◇', '◴'][index] }}</span>{{ tag }}</li>
            </ul>
          </div>

          <figure class="landing-product">
            <div class="landing-product-halo" aria-hidden="true"></div>
            <div class="landing-product-window">
              <div class="landing-window-bar"><span class="landing-window-dots" aria-hidden="true"><i></i><i></i><i></i></span><span>{{ siteName }} <span class="landing-window-slash">/</span> {{ copy.dashboard }}</span><svg viewBox="0 0 16 16" fill="none" aria-hidden="true"><path d="M3 6V3h3m4 0h3v3M3 10v3h3m4 0h3v-3" stroke="currentColor" stroke-width="1.1" stroke-linecap="round"/></svg></div>
              <TokenConsolePreview :site-name="siteName" :language="language" :is-dark="isDark" />
            </div>
            <figcaption><span class="landing-preview-dot" aria-hidden="true"></span>{{ copy.productPreview }}<span class="landing-caption-rule" aria-hidden="true"></span><span>{{ siteName }} CONSOLE</span></figcaption>
          </figure>
        </div>
      </section>

      <section class="landing-container landing-features" :aria-label="copy.capabilities">
        <article v-for="(feature, index) in copy.features" :key="feature.title" class="landing-feature">
          <div class="landing-feature-heading"><span class="landing-feature-icon" aria-hidden="true"><svg v-if="index === 0" viewBox="0 0 24 24" fill="none"><rect x="4" y="3" width="16" height="7" rx="2"/><rect x="4" y="14" width="16" height="7" rx="2"/><path d="M8 6.5h.01M8 17.5h.01M12 6.5h5M12 17.5h5"/></svg><svg v-else-if="index === 1" viewBox="0 0 24 24" fill="none"><path d="M12 3 4 6v6c0 4 4 7 8 9 4-2 8-5 8-9V6l-8-3Z"/><path d="m8 12 3 3 5-6"/></svg><svg v-else viewBox="0 0 24 24" fill="none"><path d="M4 19V5m0 14h16M8 15v-4m5 4V7m5 8v-6"/></svg></span><span class="landing-feature-number">0{{ index + 1 }}</span></div>
          <h2>{{ feature.title }}</h2>
          <p>{{ feature.description }}</p>
        </article>
      </section>

      <section class="landing-container landing-integration" aria-labelledby="landing-integration-title">
        <div class="landing-integration-copy">
          <p class="landing-section-label">API ACCESS</p>
          <h2 id="landing-integration-title">{{ copy.integration }}</h2>
          <p>{{ copy.features[0].description }}</p>
          <a v-if="docUrl" class="landing-text-link" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ copy.viewDocs }} <span aria-hidden="true">↗</span></a>
          <span class="landing-example-note">{{ copy.exampleNote }}</span>
        </div>
        <div class="landing-terminal" :aria-label="copy.terminalAlt">
          <div class="landing-terminal-header"><span class="landing-terminal-dots" aria-hidden="true"><i></i><i></i><i></i></span><span>terminal</span><span class="landing-terminal-format">HTTP / API</span></div>
          <div class="landing-terminal-body">
            <div class="landing-code-line"><span class="landing-code-prompt">$</span> <span class="landing-code-cmd">curl</span> <span class="landing-code-flag">-X POST</span> <span class="landing-code-url">/v1/messages</span></div>
            <div class="landing-code-line landing-code-comment"># Routing to upstream...</div>
            <div class="landing-code-line landing-code-response-line"><span class="landing-code-success">200 OK</span> <span class="landing-code-response">{ "content": "Hello!" }</span></div>
            <div class="landing-code-line"><span class="landing-code-prompt">$</span> <span class="landing-cursor" aria-hidden="true"></span></div>
          </div>
        </div>
      </section>

      <section class="landing-container landing-providers" aria-labelledby="landing-providers-title">
        <div class="landing-section-heading"><div><p class="landing-section-label">MODEL ECOSYSTEM</p><h2 id="landing-providers-title">{{ copy.providersTitle }}</h2></div><p>{{ copy.providersDescription }}</p></div>
        <div class="landing-provider-grid">
          <div v-for="provider in providers" :key="provider.name" class="landing-provider" :class="{ 'landing-provider--soon': provider.soon }">
            <span class="landing-provider-mark" :class="`landing-provider-mark--${provider.tone}`" aria-hidden="true">{{ provider.mark }}</span>
            <div><h3>{{ provider.name }}</h3><p><span v-if="!provider.soon" class="landing-status-dot" aria-hidden="true"></span>{{ provider.soon ? copy.soon : copy.supported }}</p></div>
          </div>
        </div>
      </section>
    </main>

    <footer class="landing-footer"><div class="landing-container landing-footer-inner"><div class="landing-footer-brand"><SiteBrandMark width="22" height="22" alt="" /><p>&copy; {{ currentYear }} {{ siteName }}. {{ copy.allRightsReserved }}</p></div><div class="landing-footer-links"><a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ copy.docs }}</a><a :href="githubUrl" target="_blank" rel="noopener noreferrer">GitHub <span aria-hidden="true">↗</span></a></div></div></footer>
  </div>
</template>

<script setup lang="ts">
import SiteBrandMark from '@/components/common/SiteBrandMark.vue'
import { computed } from 'vue'
import TokenConsolePreview from './TokenConsolePreview.vue'
import '@/styles/token-theme.css'

const props = withDefaults(defineProps<{
  siteName: string
  siteSubtitle: string
  showModelPlaza: boolean
  dashboardPath?: string
  userInitial?: string
  docUrl: string
  githubUrl: string
  language?: 'zh' | 'en'
  isDark?: boolean
}>(), { language: 'zh', isDark: true })

const emit = defineEmits<{ toggleTheme: [] }>()
const entryPath = computed(() => props.dashboardPath || '/login')
const currentYear = new Date().getFullYear()

// Existing home content is kept verbatim in both supported languages.
// Preview/example labels describe the new presentation, rather than product claims.
const messages = {
  zh: {
    navigation: '主导航', modelPlaza: '模型广场', docs: '文档', viewDocs: '查看文档', changeLanguage: 'Switch to English',
    switchToLight: '切换到浅色模式', switchToDark: '切换到深色模式', dashboard: '控制台', login: '登录', getStarted: '立即开始', goToDashboard: '进入控制台',
    heroSubtitle: '一个密钥，畅用多个 AI 模型', capabilities: '产品能力',
    tags: ['订阅转 API', '会话保持', '按量计费'],
    features: [
      { title: '一键接入', description: '获取一个 API 密钥，即可调用所有已接入的 AI 模型，无需分别申请。' },
      { title: '稳定可靠', description: '智能调度多个上游账号，自动切换和负载均衡，告别频繁报错。' },
      { title: '用多少付多少', description: '按实际使用量计费，支持设置配额上限，团队用量一目了然。' }
    ],
    providersTitle: '已支持的 AI 模型', providersDescription: '一个 API，多种选择', supported: '已支持', soon: '即将推出', more: '更多', allRightsReserved: '保留所有权利。',
    productPreview: '控制台预览 · 演示数据', productAlt: 'TOKEN 控制台界面预览，展示演示用量与调用数据', integration: '接入示意', exampleNote: '请求与响应为示意，不代表实时调用。', terminalAlt: 'API 接入终端示意'
  },
  en: {
    navigation: 'Main navigation', modelPlaza: 'Model Plaza', docs: 'Docs', viewDocs: 'View Documentation', changeLanguage: '切换为中文',
    switchToLight: 'Switch to Light Mode', switchToDark: 'Switch to Dark Mode', dashboard: 'Dashboard', login: 'Login', getStarted: 'Get Started', goToDashboard: 'Go to Dashboard',
    heroSubtitle: 'One Key, All AI Models', capabilities: 'Capabilities',
    tags: ['Subscription to API', 'Session Persistence', 'Pay As You Go'],
    features: [
      { title: 'One-Click Access', description: 'Get a single API key to call all connected AI models. No separate applications needed.' },
      { title: 'Always Reliable', description: 'Smart routing across multiple upstream accounts with automatic failover. Say goodbye to errors.' },
      { title: 'Pay What You Use', description: 'Usage-based billing with quota limits. Full visibility into team consumption.' }
    ],
    providersTitle: 'Supported AI Models', providersDescription: 'One API, Multiple Choices', supported: 'Supported', soon: 'Soon', more: 'More', allRightsReserved: 'All rights reserved.',
    productPreview: 'Console preview · Demo data', productAlt: 'TOKEN console preview showing demonstration usage and request data', integration: 'API integration', exampleNote: 'Illustrative request and response. Not a live API call.', terminalAlt: 'API integration terminal example'
  }
}
const copy = computed(() => messages[props.language])
const providers = computed(() => [
  { name: 'Claude', mark: '✳', tone: 'claude', soon: false },
  { name: 'GPT', mark: 'G', tone: 'gpt', soon: false },
  { name: 'Gemini', mark: '✦', tone: 'gemini', soon: false },
  { name: 'Antigravity', mark: 'A', tone: 'antigravity', soon: false },
  { name: copy.value.more, mark: '+', tone: 'more', soon: true }
])
</script>

<style scoped>
.token-landing { --landing-bg: #08090c; --landing-text: #f5f5f7; --landing-muted: #a0a7b4; --landing-line: rgba(205, 217, 241, .13); --landing-panel: #11151d; --landing-accent: #c1cee9; --landing-hover: rgba(255, 255, 255, .06); --landing-button-bg: #f5f5f7; --landing-button-text: #11141a; --landing-green: #9dc7b5; min-height: 100vh; overflow: hidden; background: var(--landing-bg); color: var(--landing-text); line-height: 1.65; color-scheme: dark; }
.token-landing--light { --landing-bg: #f5f6f9; --landing-text: #151a23; --landing-muted: #5d6675; --landing-line: rgba(31, 45, 67, .14); --landing-panel: #fff; --landing-accent: #445a7c; --landing-hover: rgba(41, 58, 88, .06); --landing-button-bg: #172333; --landing-button-text: #fff; --landing-green: #376c55; --tk-accent: #526b93; color-scheme: light; }
.landing-container { width: min(1280px, calc(100% - 96px)); margin-right: auto; margin-left: auto; }
.token-landing a { color: inherit; text-decoration: none; }
.token-landing button { font: inherit; }
.token-landing a, .token-landing button { -webkit-tap-highlight-color: transparent; }
.token-landing a:focus-visible, .token-landing button:focus-visible { outline: 2px solid var(--landing-accent); outline-offset: 5px; }
.landing-header { position: relative; z-index: 2; border-bottom: 1px solid var(--landing-line); }
.landing-nav { display: flex; min-height: 80px; align-items: center; justify-content: space-between; gap: 24px; }
.landing-brand { display: inline-flex; min-width: 0; align-items: center; gap: 11px; font-size: 20px; font-weight: 600; letter-spacing: .055em; }
.landing-brand img { width: 32px; height: 32px; object-fit: contain; flex-shrink: 0; }
.landing-brand span { overflow-wrap: anywhere; }
.token-landing--light img[src$="dsh-desktop-mark.svg"] { filter: brightness(0); opacity: .84; }
.landing-nav-actions { display: flex; flex-shrink: 0; align-items: center; gap: 24px; }
.landing-nav-link { color: var(--landing-muted) !important; font-size: 14px; transition: color .2s; }
.landing-nav-link:hover { color: var(--landing-text) !important; }
.landing-nav-separator { width: 1px; height: 18px; background: var(--landing-line); }
.landing-icon-button { display: flex; min-width: 36px; min-height: 40px; align-items: center; justify-content: center; gap: 7px; padding: 5px; border: 0; border-radius: 6px; background: transparent; color: var(--landing-muted); cursor: pointer; }
.landing-icon-button:hover { background: var(--landing-hover); color: var(--landing-text); }
.landing-icon-button svg { width: 18px; height: 18px; }
.landing-language { font-size: 12px !important; }
.landing-nav-login { display: inline-flex; min-height: 37px; align-items: center; gap: 8px; padding: 5px 17px; border: 1px solid var(--landing-line); border-radius: 6px; background: var(--landing-hover); font-size: 13px; }
.landing-nav-login:hover { border-color: var(--landing-accent); }
.landing-avatar { display: grid; width: 23px; height: 23px; place-items: center; margin-left: -8px; border-radius: 50%; background: var(--landing-accent); color: var(--landing-bg); font-size: 11px; font-weight: 600; }
.landing-hero { position: relative; padding: 100px 0 72px; }
.landing-hero-glow { position: absolute; inset: -80px 0 -50px; pointer-events: none; background: radial-gradient(ellipse at 71% 42%, rgba(104, 135, 191, .23), transparent 49%), radial-gradient(ellipse at 39% 27%, rgba(69, 87, 130, .12), transparent 52%); }
.landing-hero-glow::before { content: ''; position: absolute; width: 1000px; height: 1000px; top: -620px; left: -280px; background: url('/token-brand-ambient.svg') center / contain no-repeat; opacity: .38; filter: blur(22px) drop-shadow(0 0 70px #dce7ff6b); transform: rotate(-18deg); }
.landing-hero-glow::after { position: absolute; inset: 0; content: ''; background-image: radial-gradient(rgba(185, 202, 231, .36) .7px, transparent .7px); background-size: 24px 24px; opacity: .22; mask-image: radial-gradient(ellipse at 66% 39%, #000, transparent 66%); }
.landing-hero-grid { position: relative; display: grid; grid-template-columns: minmax(360px, .39fr) minmax(0, .61fr); align-items: center; gap: 40px; min-height: 500px; }
.landing-hero-copy { position: relative; z-index: 1; max-width: 470px; align-self: start; padding-top: 105px; padding-bottom: 36px; animation: landing-appear .7s ease-out both; }
.landing-eyebrow { display: flex; align-items: center; gap: 9px; margin: 0 0 26px; color: var(--landing-accent); font-size: 12px; font-weight: 500; letter-spacing: .13em; }
.landing-eyebrow > span:first-child { width: 5px; height: 5px; flex-shrink: 0; background: var(--landing-accent); }
.landing-eyebrow-divider { margin: 0 2px; opacity: .4; }
.landing-hero h1 { max-width: 470px; margin: 0; font-size: clamp(42px, 3.5vw, 50px); font-weight: 500; line-height: 1.24; letter-spacing: -.045em; text-wrap: balance; }
.landing-hero h1 > span { display: block; white-space: nowrap; }
.landing-subtitle { max-width: 420px; margin: 26px 0 0; color: var(--landing-muted); font-size: 16px; line-height: 1.85; white-space: pre-wrap; overflow-wrap: anywhere; }
.landing-hero-actions { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 32px; }
.landing-button { display: inline-flex; min-height: 46px; align-items: center; justify-content: center; gap: 20px; padding: 10px 21px; border: 1px solid transparent; border-radius: 6px; font-size: 14px; font-weight: 500; transition: background .2s, border-color .2s, transform .2s; }
.landing-button:hover { transform: translateY(-2px); }
.landing-button-primary { background: var(--landing-button-bg); color: var(--landing-button-text) !important; box-shadow: 0 4px 16px #00000015; }
.landing-button-primary:hover { filter: brightness(.93); }
.landing-button-secondary { border-color: var(--landing-line); background: var(--landing-hover); }
.landing-button-secondary:hover { border-color: var(--landing-accent); }
.landing-button svg { width: 17px; height: 17px; }
.landing-tags { display: flex; flex-wrap: wrap; gap: 11px 20px; margin: 32px 0 0; padding: 0; list-style: none; }
.landing-tags li { display: flex; align-items: center; gap: 7px; color: var(--landing-muted); font-size: 12px; white-space: nowrap; }
.landing-tag-mark { color: var(--landing-accent); font-size: 16px; }
.landing-product { position: relative; width: calc(100% + 130px); min-width: 0; margin: 0; padding-top: 10px; }
.landing-product-halo { position: absolute; inset: 14% -9% 1%; border-radius: 50%; background: #7999c524; filter: blur(70px); pointer-events: none; }
.landing-product-window { container: console-window / inline-size; position: relative; overflow: hidden; border: 1px solid rgba(189, 209, 242, .27); border-radius: 12px; background: #10141b; box-shadow: -14px 18px 80px #0007, 0 0 0 6px #a4bbdf05, inset 0 1px #ffffff14; }
.landing-window-bar { display: flex; height: 37px; align-items: center; justify-content: space-between; padding: 0 15px; border-bottom: 1px solid #ffffff10; background: linear-gradient(#252b36, #1c222c); color: #b8c1d0; font-size: 11px; letter-spacing: .04em; }
.landing-window-bar > svg { width: 13px; height: 13px; color: #8c97aa; }
.landing-window-dots { display: flex; gap: 5px; }
.landing-window-dots i { width: 6px; height: 6px; border-radius: 50%; background: #647186; }
.landing-window-dots i:first-child { background: #a3b0c5; }
.landing-window-slash { padding: 0 6px; color: #647186; }
.landing-product figcaption { display: flex; align-items: center; gap: 9px; margin-top: 25px; padding-right: 30px; color: var(--landing-muted); font-size: 12px; }
.landing-preview-dot { width: 5px; height: 5px; flex-shrink: 0; border-radius: 50%; background: var(--landing-accent); }
.landing-caption-rule { width: 40px; height: 1px; margin: 0 8px; background: var(--landing-line); }
.landing-product figcaption > span:last-child { font-size: 10px; letter-spacing: .16em; }
.landing-features { position: relative; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 24px; padding-top: 34px; border-top: 1px solid var(--landing-line); }
.landing-feature { padding: 8px 30px 26px 0; }
.landing-feature + .landing-feature { padding-left: 30px; border-left: 1px solid var(--landing-line); }
.landing-feature-heading { display: flex; align-items: center; justify-content: space-between; margin-bottom: 24px; }
.landing-feature-icon { display: grid; width: 42px; height: 42px; place-items: center; border: 1px solid var(--landing-line); border-radius: 10px; background: linear-gradient(145deg, var(--landing-hover), transparent); color: var(--landing-accent); }
.landing-feature-icon svg { width: 23px; height: 23px; stroke: currentColor; stroke-width: 1.25; stroke-linecap: round; stroke-linejoin: round; }
.landing-feature-number { color: var(--landing-muted); font-family: 'SFMono-Regular', Consolas, monospace; font-size: 12px; }
.landing-feature h2 { margin: 0 0 12px; font-size: 20px; font-weight: 500; letter-spacing: -.025em; }
.landing-feature p { margin: 0; color: var(--landing-muted); font-size: 14px; line-height: 1.9; }
.landing-integration { display: grid; grid-template-columns: minmax(0, .39fr) minmax(0, .61fr); align-items: center; gap: 72px; margin-top: 80px; padding: 42px; border: 1px solid var(--landing-line); border-radius: 12px; background: linear-gradient(115deg, var(--landing-panel), transparent); }
.landing-section-label { margin: 0 0 14px; color: var(--landing-accent); font-size: 11px; letter-spacing: .17em; }
.landing-integration h2, .landing-section-heading h2 { margin: 0; font-size: 28px; font-weight: 500; letter-spacing: -.035em; }
.landing-integration-copy > p:not(.landing-section-label) { margin: 18px 0; color: var(--landing-muted); font-size: 14px; line-height: 1.85; }
.landing-text-link { display: inline-flex; align-items: center; gap: 18px; font-size: 13px; }
.landing-text-link:hover { text-decoration: underline; text-underline-offset: 4px; }
.landing-example-note { display: block; margin-top: 24px; color: var(--landing-muted); font-size: 12px; }
.landing-terminal { overflow: hidden; min-width: 0; border: 1px solid #52627959; border-radius: 9px; background: #0b1018; color: #d5deeb; box-shadow: 0 14px 42px #0003; }
.landing-terminal-header { display: flex; min-height: 41px; align-items: center; gap: 16px; padding: 0 17px; border-bottom: 1px solid #ffffff0b; background: #171e29; color: #a1adbf; font-family: 'SFMono-Regular', Consolas, monospace; font-size: 12px; }
.landing-terminal-dots { display: flex; gap: 6px; }
.landing-terminal-dots i { width: 7px; height: 7px; border-radius: 50%; background: #d7827d; }
.landing-terminal-dots i:nth-child(2) { background: #d9bc79; }
.landing-terminal-dots i:nth-child(3) { background: #83b49c; }
.landing-terminal-format { margin-left: auto; color: #79879b; font-size: 10px; }
.landing-terminal-body { display: grid; gap: 18px; padding: 28px 24px 30px; overflow-wrap: anywhere; font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', monospace; font-size: 13px; line-height: 1.75; }
.landing-code-line { min-height: 23px; }
.landing-code-prompt { margin-right: 10px; color: #9dc7b5; }
.landing-code-cmd { color: #c9d7f0; }
.landing-code-flag { color: #b5abc9; }
.landing-code-url { color: #a7c8ce; }
.landing-code-comment { color: #8a98ad; font-style: italic; }
.landing-code-response-line { display: flex; flex-wrap: wrap; align-items: baseline; gap: 10px; }
.landing-code-success { padding: 2px 7px; border: 1px solid #9dc7b526; border-radius: 4px; background: #9dc7b50d; color: #a1d0b9; font-size: 12px; }
.landing-code-response { color: #d7c8a1; }
.landing-cursor { display: inline-block; width: 7px; height: 15px; vertical-align: -2px; background: #a9c8b8; animation: landing-cursor 1.1s step-end infinite; }
.landing-providers { margin-top: 80px; margin-bottom: 96px; }
.landing-section-heading { display: flex; align-items: flex-end; justify-content: space-between; gap: 24px; margin-bottom: 30px; }
.landing-section-heading > p { margin: 0 0 3px; color: var(--landing-muted); font-size: 14px; }
.landing-provider-grid { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 16px; }
.landing-provider { display: flex; align-items: center; gap: 14px; min-width: 0; min-height: 96px; padding: 18px; border: 1px solid var(--landing-line); border-radius: 8px; background: linear-gradient(135deg, var(--landing-hover), transparent); }
.landing-provider-mark { display: grid; width: 36px; height: 36px; flex-shrink: 0; place-items: center; border: 1px solid var(--landing-line); border-radius: 8px; font-size: 22px; font-weight: 500; }
.landing-provider-mark--claude { color: #d9a58e; background: #d9a58e0d; }
.landing-provider-mark--gpt { color: #9ac0b3; background: #9ac0b30d; font-size: 19px; }
.landing-provider-mark--gemini { color: #a6b8dd; background: #a6b8dd0d; }
.landing-provider-mark--antigravity { color: #c5adc4; background: #c5adc40d; font-size: 19px; }
.landing-provider-mark--more { color: var(--landing-muted); font-weight: 300; }
.landing-provider h3 { margin: 0; font-size: 14px; font-weight: 500; overflow-wrap: anywhere; }
.landing-provider p { display: flex; align-items: center; gap: 5px; margin: 6px 0 0; color: var(--landing-muted); font-size: 12px; }
.landing-status-dot { width: 4px; height: 4px; flex-shrink: 0; border-radius: 50%; background: var(--landing-green); }
.landing-provider--soon { border-style: dashed; }
.landing-footer { border-top: 1px solid var(--landing-line); }
.landing-footer-inner { display: flex; min-height: 99px; align-items: center; justify-content: space-between; gap: 24px; }
.landing-footer-brand { display: flex; align-items: center; gap: 12px; }
.landing-footer-brand img { width: 22px; height: 22px; object-fit: contain; opacity: .7; }
.landing-footer-brand p { margin: 0; color: var(--landing-muted); font-size: 12px; }
.landing-footer-links { display: flex; gap: 26px; color: var(--landing-muted); font-size: 12px; }
.landing-footer-links a:hover { color: var(--landing-text); }
.landing-footer-links span { margin-left: 6px; }
.token-landing--light .landing-hero-glow { background: radial-gradient(ellipse at 71% 42%, #9cb1d437, transparent 53%), radial-gradient(ellipse at 25% 30%, #e2e8f2, transparent 60%); }
.token-landing--light .landing-product-window { border-color: #50678457; box-shadow: -12px 24px 70px #334a6a26, 0 0 0 6px #334a6a04; }
.token-landing--light .landing-provider-mark--claude { color: #a55e40; }
.token-landing--light .landing-provider-mark--gpt { color: #3a7562; }
.token-landing--light .landing-provider-mark--gemini { color: #526eaa; }
.token-landing--light .landing-provider-mark--antigravity { color: #8b5b88; }
@keyframes landing-appear { from { opacity: 0; transform: translateY(12px); } to { opacity: 1; transform: translateY(0); } }
@keyframes landing-cursor { 0%, 50% { opacity: 1; } 51%, 100% { opacity: 0; } }
@media (min-width: 1550px) { .landing-product { width: calc(100% + min(230px, (100vw - 1280px) / 2)); } .landing-hero { padding-top: 112px; padding-bottom: 88px; } }
@media (max-width: 1150px) { .landing-container { width: calc(100% - 64px); } .landing-nav-actions { gap: 16px; } .landing-hero-grid { grid-template-columns: minmax(330px, .4fr) minmax(0, .6fr); gap: 28px; min-height: 440px; } .landing-product { width: calc(100% + 100px); } .landing-hero h1 { font-size: 40px; } .landing-provider-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); } .landing-integration { gap: 36px; padding: 32px; } }
@media (max-width: 900px) { .landing-nav-actions { gap: 10px; } .landing-hero { padding: 64px 0 54px; } .landing-hero-grid { grid-template-columns: minmax(0, 1fr); gap: 42px; } .landing-hero-copy { max-width: 600px; padding-top: 0; padding-bottom: 0; } .landing-hero h1 { max-width: 550px; font-size: 48px; } .landing-subtitle { max-width: 520px; } .landing-product { width: 100%; padding: 0; } .landing-product-window { transform: none; } .landing-product figcaption { margin-top: 18px; } .landing-features { gap: 20px; } .landing-feature { padding-right: 8px; } .landing-feature + .landing-feature { padding-left: 20px; } .landing-integration { grid-template-columns: minmax(0, 1fr); gap: 28px; } .landing-integration-copy { max-width: 540px; } .landing-example-note { margin-top: 18px; } }
@media (max-width: 640px) { .landing-container { width: calc(100% - 40px); } .landing-nav { min-height: 76px; flex-wrap: wrap; gap: 12px; padding-top: 16px; padding-bottom: 16px; } .landing-brand { font-size: 18px; } .landing-brand img { width: 27px; height: 27px; } .landing-nav-actions { flex-wrap: wrap; justify-content: flex-end; gap: 6px 12px; } .landing-nav-link { font-size: 12px; } .landing-nav-separator { display: none; } .landing-language { font-size: 12px !important; } .landing-icon-button { min-width: 32px; min-height: 36px; } .landing-language svg { display: none; } .landing-nav-login { min-height: 34px; padding: 5px 12px; font-size: 12px; } .landing-hero { padding-top: 52px; } .landing-hero-grid { gap: 36px; } .landing-eyebrow { margin-bottom: 22px; font-size: 10px; } .landing-hero h1 { max-width: 440px; font-size: 42px; } .landing-subtitle { margin-top: 23px; font-size: 15px; } .landing-hero-actions { margin-top: 27px; } .landing-button { gap: 14px; padding-right: 18px; padding-left: 18px; font-size: 13px; } .landing-tags { gap: 12px 18px; margin-top: 25px; } .landing-tags li { font-size: 12px; } .landing-product-window { border-radius: 7px; } .landing-window-bar { height: 29px; padding: 0 10px; font-size: 9px; } .landing-product figcaption { flex-wrap: wrap; gap: 7px; padding-right: 0; font-size: 11px; } .landing-caption-rule, .landing-product figcaption > span:last-child { display: none; } .landing-features { grid-template-columns: minmax(0, 1fr); gap: 0; padding-top: 0; } .landing-feature, .landing-feature + .landing-feature { padding: 26px 0; border-left: 0; } .landing-feature + .landing-feature { border-top: 1px solid var(--landing-line); } .landing-feature-heading { margin-bottom: 18px; } .landing-feature h2 { font-size: 21px; } .landing-feature p { font-size: 15px; } .landing-integration { gap: 26px; margin-top: 40px; padding: 24px 20px; } .landing-integration h2, .landing-section-heading h2 { font-size: 26px; } .landing-terminal-body { gap: 16px; padding: 22px 16px; font-size: 12px; } .landing-terminal-header { gap: 12px; padding: 0 13px; } .landing-terminal-format { display: none; } .landing-code-response-line { gap: 7px; } .landing-providers { margin-top: 56px; margin-bottom: 56px; } .landing-section-heading { align-items: flex-start; flex-direction: column; gap: 12px; margin-bottom: 24px; } .landing-section-heading > p { font-size: 14px; } .landing-provider-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; } .landing-provider { min-height: 92px; gap: 10px; padding: 14px 12px; } .landing-provider-mark { width: 31px; height: 31px; font-size: 19px; } .landing-provider h3 { font-size: 13px; } .landing-provider p { font-size: 12px; } .landing-footer-inner { min-height: 116px; align-items: flex-start; flex-direction: column; justify-content: center; gap: 14px; padding: 24px 0; } .landing-footer-brand { gap: 9px; } .landing-footer-brand p { font-size: 11px; } .landing-footer-links { padding-left: 31px; font-size: 12px; } }
@media (max-width: 420px) { .landing-nav { align-items: flex-start; } .landing-nav-actions { width: 100%; justify-content: space-between; } .landing-hero h1 { font-size: clamp(28px, 10vw, 39px); } .landing-product figcaption { font-size: 10px; } .landing-provider { gap: 8px; padding-right: 9px; padding-left: 9px; } }
@media (prefers-reduced-motion: reduce) { .landing-hero-copy, .landing-product, .landing-cursor { animation: none; } .token-landing * { transition: none; scroll-behavior: auto; } .landing-button:hover { transform: none; } }
</style>
