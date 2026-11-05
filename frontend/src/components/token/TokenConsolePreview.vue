<template>
  <div class="console-preview" :class="{ 'console-preview--light': !isDark }" role="img" :aria-label="tx('控制台预览 · 演示数据')">
    <aside class="cp-sidebar" aria-hidden="true">
      <div class="cp-brand"><SiteBrandMark alt="" /><span>{{ siteName }}</span></div>
      <div class="cp-workspace"><span class="cp-avatar">A</span><span>{{ tx('个人工作空间') }}<small>Alex</small></span></div>
      <span class="cp-nav-label">WORKSPACE</span>
      <div class="cp-navigation">
        <div v-for="item in navigation" :key="item.label" :class="{ 'is-active': item.active }"><Icon :name="item.icon" size="sm" /><span>{{ tx(item.label) }}</span><small v-if="item.label === 'API 密钥'">3</small></div>
      </div>
      <div class="cp-sidebar-footer"><Icon name="terminal" size="sm" /><p>{{ tx('一个密钥，连接你的 AI 工作流。') }}</p><span>{{ tx('查看接入配置') }} ↗</span></div>
    </aside>

    <div class="cp-body">
      <div class="cp-topbar"><span>{{ tx('工作空间') }}<i>/</i><strong>{{ tx('概览') }}</strong></span><span class="cp-demo">{{ tx('演示数据') }}</span></div>
      <div class="cp-content">
        <div class="cp-heading"><div><h2>{{ tx('用量概览') }}</h2><p>{{ tx('模型调用、账户用量，一目了然。') }}</p></div><span class="cp-create"><Icon name="plus" size="sm" />{{ tx('创建 API 密钥') }}</span></div>
        <div class="cp-section-tabs"><span class="is-active">{{ tx('概览') }}</span><span>{{ tx('用量分析') }}</span><span>{{ tx('调用记录') }}</span><span>{{ tx('累计统计') }}</span></div>

        <div class="cp-metrics">
          <div v-for="metric in metrics" :key="metric.label" class="cp-metric"><span>{{ tx(metric.label) }}</span><strong><small v-if="metric.currency">$</small>{{ metric.value }}<small v-if="metric.unit">{{ metric.unit }}</small></strong><small class="cp-metric-note">{{ tx(metric.note) }}</small></div>
        </div>
        <div class="cp-context"><span><i />2 {{ tx('个活跃密钥 /') }} 3 {{ tx('个密钥') }}</span><span>8.6 RPM · 7.2K TPM</span></div>

        <div class="cp-analysis-title"><strong>{{ tx('用量分析') }}</strong><span><Icon name="calendar" size="sm" />10/29 — 11/04</span></div>
        <div class="cp-analysis-grid">
          <section class="cp-panel cp-trend">
            <div class="cp-panel-title"><h3>{{ tx('用量趋势') }}</h3><Icon name="chart" size="sm" /></div>
            <div class="cp-chart-tabs"><span class="is-active">{{ tx('请求次数') }}</span><span>Tokens</span><span>{{ tx('实际消耗') }}</span><small>{{ tx('按日') }}</small></div>
            <div class="cp-chart">
              <div class="cp-y-axis"><span>2.4K</span><span>1.8K</span><span>1.2K</span><span>600</span><span>0</span></div>
              <div class="cp-plot"><svg viewBox="0 0 500 180" preserveAspectRatio="none" aria-hidden="true"><defs><linearGradient id="cp-area-fill" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="currentColor" stop-opacity=".07" /><stop offset="1" stop-color="currentColor" stop-opacity="0" /></linearGradient></defs><path v-for="y in [8, 48, 88, 128, 168]" :key="y" :d="`M0 ${y} H500`" class="cp-gridline" /><path :d="area" fill="url(#cp-area-fill)" /><path :d="line" class="cp-line" vector-effect="non-scaling-stroke" /></svg><div class="cp-x-axis"><span>10/29</span><span>10/31</span><span>11/02</span><span>11/04</span></div></div>
            </div>
            <div class="cp-chart-total"><span>{{ tx('区间') }}{{ tx('请求次数') }}</span><strong>8,642</strong></div>
          </section>
          <section class="cp-panel cp-models">
            <div class="cp-panel-title"><h3>{{ tx('模型使用排行') }}</h3><Icon name="cube" size="sm" /></div>
            <div v-for="(model, index) in models" :key="model.name" class="cp-model"><div><span>{{ index + 1 }}</span><strong>{{ model.name }}</strong><small>{{ model.requests }}</small></div><div class="cp-track"><i :style="{ width: model.share + '%' }" /></div><p><span>{{ model.tokens }} tokens</span><span>{{ model.share }}%</span></p></div>
          </section>
        </div>

        <section class="cp-panel cp-recent"><div class="cp-panel-title"><h3>{{ tx('近期调用') }}</h3><span>{{ tx('查看全部') }} ↗</span></div><div class="cp-request"><span><i />deepseek-chat</span><span>3,520 tokens</span><strong>$0.0042</strong></div><div class="cp-request"><span><i />claude-sonnet</span><span>2,560 tokens</span><strong>$0.0186</strong></div></section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import SiteBrandMark from '@/components/common/SiteBrandMark.vue'
import { computed } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import { tokenText } from './token-copy'

const props = withDefaults(defineProps<{ siteName: string; language?: 'zh' | 'en'; isDark?: boolean }>(), { language: 'zh', isDark: true })
const tx = (key: string) => tokenText(props.language, key)
const navigation = [
  { label: '概览', icon: 'grid' as const, active: true },
  { label: 'API 密钥', icon: 'key' as const },
  { label: '使用记录', icon: 'chart' as const },
  { label: '模型广场', icon: 'cube' as const },
  { label: '我的订阅', icon: 'creditCard' as const },
  { label: '兑换', icon: 'gift' as const },
  { label: '个人资料', icon: 'user' as const },
]
const metrics = [
  { label: '可用余额', value: '128.50', currency: true, note: '兑换余额' },
  { label: '今日消耗', value: '3.2800', currency: true, note: '实际扣除' },
  { label: '今日请求', value: '1,284', note: '累计 8,642' },
  { label: '今日 Tokens', value: '860.0K', note: '输入与输出' },
  { label: '平均响应时间', value: '1.24', unit: 's', note: '累计请求平均' },
]
const models = [
  { name: 'deepseek-chat', requests: '4,321', tokens: '3.51M', share: 50 },
  { name: 'claude-sonnet', requests: '2,674', tokens: '1.68M', share: 30.9 },
  { name: 'gpt', requests: '1,647', tokens: '950K', share: 19.1 },
]
const points = [812, 1054, 940, 1680, 1342, 1530, 1284].map((value, index) => ({ x: 6 + index * 81.3, y: 168 - value / 2400 * 160 }))
const line = computed(() => points.map((point, index) => `${index ? 'L' : 'M'}${point.x} ${point.y}`).join(' '))
const area = computed(() => `${line.value} L${points[points.length - 1].x} 168 L${points[0].x} 168 Z`)
</script>

<style scoped>
/* Text is laid out at its final size. Only the plot geometry uses a viewBox. */
.console-preview { --cp-bg: #0b0d12; --cp-sidebar: #0d1017; --cp-panel: #131720; --cp-raised: #1b202b; --cp-line: #c2d2f024; --cp-text: #eef2f8; --cp-muted: #a4afc0; --cp-accent: #bdcdec; display: grid; grid-template-columns: 152px minmax(0, 1fr); width: 100%; color: var(--cp-text); background: var(--cp-bg); font: 12px/1.5 'DM Sans', 'PingFang SC', -apple-system, sans-serif; font-variant-numeric: tabular-nums; text-align: left; }
.console-preview *, .console-preview *::before, .console-preview *::after { box-sizing: border-box; }
.console-preview p, .console-preview h2, .console-preview h3 { margin: 0; }
.console-preview small { font-size: 12px; }
.cp-sidebar { display: flex; flex-direction: column; min-width: 0; padding: 0 11px 16px; border-right: 1px solid var(--cp-line); background: var(--cp-sidebar); }
.cp-brand { display: flex; align-items: center; gap: 6px; height: 60px; white-space: nowrap; font-weight: 500; }
.cp-brand img { width: 28px; height: 28px; flex: none; object-fit: contain; }
.cp-workspace { display: flex; align-items: center; gap: 8px; padding: 10px 8px; border: 1px solid var(--cp-line); border-radius: 7px; }
.cp-workspace small { display: block; color: var(--cp-muted); }
.cp-avatar { display: inline-flex; justify-content: center; align-items: center; width: 25px; height: 25px; border: 1px solid var(--cp-line); border-radius: 6px; background: var(--cp-raised); }
.cp-nav-label { margin: 24px 7px 12px; color: var(--cp-muted); font-size: 12px; letter-spacing: .07em; }
.cp-navigation { display: grid; gap: 5px; }
.cp-navigation > div { display: flex; align-items: center; gap: 9px; min-height: 36px; padding: 0 8px; border: 1px solid transparent; border-radius: 7px; color: var(--cp-muted); white-space: nowrap; }
.cp-navigation > div.is-active { background: #becff414; border-color: #c1d1ef1c; color: var(--cp-text); }
.cp-navigation small { margin-left: auto; padding: 0 4px; border: 1px solid var(--cp-line); border-radius: 3px; }
.cp-navigation svg { width: 14px; height: 14px; flex: none; }
.cp-sidebar-footer { padding: 44px 7px 0; margin-top: auto; color: var(--cp-muted); }
.cp-sidebar-footer p { margin: 10px 0 13px; line-height: 1.9; }
.cp-sidebar-footer > span { color: var(--cp-text); }
.cp-body { min-width: 0; }
.cp-topbar { display: flex; justify-content: space-between; align-items: center; gap: 12px; height: 42px; padding: 0 20px; border-bottom: 1px solid var(--cp-line); color: var(--cp-muted); }
.cp-topbar i { padding: 0 12px; font-style: normal; }
.cp-topbar strong { color: var(--cp-text); font-weight: 500; }
.cp-demo { padding: 2px 6px; border: 1px solid var(--cp-line); border-radius: 4px; white-space: nowrap; }
.cp-content { padding: 18px 20px 16px; }
.cp-heading { display: flex; align-items: center; justify-content: space-between; gap: 14px; }
.cp-heading h2 { font-size: 20px; font-weight: 550; line-height: 1.3; letter-spacing: -.4px; }
.cp-heading p { margin-top: 4px; color: var(--cp-muted); }
.cp-create { display: inline-flex; align-items: center; justify-content: center; gap: 6px; padding: 7px 10px; border-radius: 5px; background: #edf0f5; color: #192132; white-space: nowrap; }
.cp-create svg { width: 13px; height: 13px; }
.cp-section-tabs { display: flex; flex-wrap: wrap; gap: 6px 23px; margin: 14px 0; border-bottom: 1px solid var(--cp-line); color: var(--cp-muted); }
.cp-section-tabs span { padding-bottom: 10px; white-space: nowrap; }
.cp-section-tabs .is-active { border-bottom: 2px solid var(--cp-accent); color: var(--cp-text); }
.cp-metrics { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 9px; }
.cp-metric { display: flex; flex-direction: column; min-width: 0; padding: 13px 11px 12px; border: 1px solid var(--cp-line); border-radius: 7px; background: linear-gradient(130deg, #ffffff04, transparent), var(--cp-panel); }
.cp-metric > span { color: var(--cp-muted); }
.cp-metric > strong { display: flex; align-items: baseline; gap: 2px; margin: 14px 0 9px; font-size: 23px; font-weight: 500; line-height: 1.2; letter-spacing: -.6px; white-space: nowrap; }
.cp-metric > strong small { color: var(--cp-muted); font-weight: 400; letter-spacing: 0; }
.cp-metric-note { color: var(--cp-muted); }
.cp-context { display: flex; justify-content: space-between; flex-wrap: wrap; gap: 7px; margin: 10px 0 17px; color: var(--cp-muted); }
.cp-context > span:first-child { display: flex; align-items: center; gap: 4px; }
.cp-context i { display: inline-block; width: 4px; height: 4px; margin-right: 2px; border-radius: 50%; background: var(--cp-accent); }
.cp-analysis-title { display: flex; justify-content: space-between; gap: 12px; align-items: center; margin-bottom: 10px; }
.cp-analysis-title > strong { font-size: 13px; font-weight: 500; }
.cp-analysis-title > span { display: flex; align-items: center; gap: 7px; padding: 4px 8px; border: 1px solid var(--cp-line); border-radius: 5px; color: var(--cp-muted); }
.cp-analysis-title svg { width: 13px; height: 13px; }
.cp-analysis-grid { display: grid; grid-template-columns: minmax(0, 1fr) 194px; gap: 12px; }
.cp-panel { min-width: 0; overflow: hidden; border: 1px solid var(--cp-line); border-radius: 7px; background: var(--cp-panel); }
.cp-panel-title { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 14px 0; }
.cp-panel-title h3 { font-size: 13px; font-weight: 550; }
.cp-panel-title > svg, .cp-panel-title > span { color: var(--cp-muted); }
.cp-chart-tabs { display: flex; align-items: center; gap: 11px; padding: 12px 14px 0; color: var(--cp-muted); white-space: nowrap; }
.cp-chart-tabs .is-active { color: var(--cp-text); }
.cp-chart-tabs small { margin-left: auto; }
.cp-chart { display: flex; gap: 10px; height: 148px; padding: 12px 14px 0 12px; }
.cp-y-axis { display: flex; justify-content: space-between; flex-direction: column; flex: none; width: 33px; padding-bottom: 29px; color: var(--cp-muted); text-align: right; }
.cp-plot { min-width: 0; flex: 1; color: #8496f6; }
.console-preview--light .cp-plot { color: #5d6fc9; }
.cp-plot svg { display: block; width: 100%; height: 100px; overflow: visible; }
.cp-gridline { fill: none; stroke: color-mix(in srgb, var(--cp-line) 60%, transparent); stroke-dasharray: 2 5; vector-effect: non-scaling-stroke; }
.cp-line { fill: none; stroke: currentColor; stroke-width: 1.75; stroke-linecap: round; stroke-linejoin: round; }
.cp-x-axis { display: flex; justify-content: space-between; gap: 8px; padding-top: 9px; color: var(--cp-muted); }
.cp-chart-total { display: flex; align-items: center; gap: 12px; margin-top: 4px; padding: 7px 14px; border-top: 1px solid var(--cp-line); color: var(--cp-muted); }
.cp-chart-total strong { font-weight: 500; color: var(--cp-text); }
.cp-model { padding: 0 14px; margin-top: 19px; }
.cp-model > div:first-child { display: flex; align-items: center; gap: 7px; }
.cp-model > div:first-child > span { color: var(--cp-muted); }
.cp-model strong { flex: 1; font-size: 12px; font-weight: 500; }
.cp-model small { color: var(--cp-muted); }
.cp-track { height: 3px; margin: 9px 0 6px 14px; background: var(--cp-line); border-radius: 2px; }
.cp-track i { display: block; height: 100%; border-radius: inherit; background: #8496f6; }
.cp-model:nth-child(3) .cp-track i { background: #b3a1ee; }
.cp-model:nth-child(4) .cp-track i { background: #6fc8b0; }
.console-preview--light .cp-track i { background: #5d6fc9; }
.console-preview--light .cp-model:nth-child(3) .cp-track i { background: #9273c7; }
.console-preview--light .cp-model:nth-child(4) .cp-track i { background: #358d77; }
.cp-model p { display: flex; justify-content: space-between; gap: 8px; margin-left: 14px; color: var(--cp-muted); }
.cp-recent { display: grid; grid-template-columns: 94px minmax(0, 1fr); margin-top: 12px; }
.cp-recent .cp-panel-title { grid-row: 1 / span 2; flex-direction: column; align-items: flex-start; justify-content: center; gap: 5px; padding: 10px 12px; border-right: 1px solid var(--cp-line); }
.cp-request { grid-column: 2; display: flex; justify-content: space-between; gap: 12px; padding: 7px 14px; border-top: 1px solid var(--cp-line); color: var(--cp-muted); }
.cp-request > span:first-child { color: var(--cp-text); }
.cp-request strong { font-weight: 400; color: var(--cp-text); }
.cp-request i { display: inline-block; width: 4px; height: 4px; margin-right: 7px; border-radius: 50%; background: #9ebfb2; vertical-align: middle; }
.console-preview--light { --cp-bg: #f5f7fb; --cp-sidebar: #f8f9fc; --cp-panel: #fff; --cp-raised: #eef2f8; --cp-line: #25416c22; --cp-text: #25334b; --cp-muted: #58677f; --cp-accent: #526e9f; }
.console-preview--light .cp-brand img { filter: brightness(0); opacity: .84; }
.console-preview--light .cp-create { background: #25334b; color: #fff; }
@container console-window (max-width: 850px) { .console-preview { grid-template-columns: 144px minmax(0, 1fr); } .cp-sidebar { padding-right: 8px; padding-left: 8px; } .cp-brand { gap: 4px; } .cp-brand img { width: 24px; height: 24px; } .cp-content { padding-right: 16px; padding-left: 16px; } .cp-metric { padding-right: 8px; padding-left: 8px; } .cp-metric > strong { font-size: 21px; } .cp-analysis-grid { grid-template-columns: minmax(0, 1fr) 184px; } .cp-chart-tabs { gap: 8px; } .cp-panel-title { padding-right: 12px; padding-left: 12px; } .cp-model { padding-right: 12px; padding-left: 12px; } }
@container console-window (max-width: 600px) { .console-preview { grid-template-columns: minmax(0, 1fr); } .cp-sidebar { display: none; } .cp-content { padding: 18px 14px; } .cp-topbar { padding: 0 14px; } .cp-heading { align-items: flex-start; flex-direction: column; } .cp-heading p { max-width: 28ch; } .cp-section-tabs { gap: 18px; } .cp-metric { padding: 12px 9px; } .cp-metric > strong { font-size: 20px; } .cp-metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); } .cp-metric:last-child { grid-column: span 2; flex-direction: row; align-items: center; justify-content: space-between; gap: 8px; } .cp-metric:last-child > strong { margin: 0; } .cp-metric:last-child > small { display: none; } .cp-analysis-grid { grid-template-columns: minmax(0, 1fr); } .cp-models { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); padding-bottom: 14px; } .cp-models > .cp-panel-title { grid-column: 1 / -1; } .cp-model { padding-right: 8px; padding-left: 8px; } .cp-model > div:first-child { flex-wrap: wrap; } .cp-model strong { min-width: calc(100% - 20px); overflow-wrap: anywhere; } .cp-model > div:first-child > small { margin-left: 14px; } .cp-model p { flex-wrap: wrap; gap: 1px; } .cp-context > span:last-child { display: none; } .cp-chart-tabs { gap: 10px; } .cp-chart { padding-right: 12px; } .cp-x-axis { gap: 3px; } .cp-x-axis > span:nth-child(2) { display: none; } .cp-request { gap: 8px; } .cp-request > span:nth-child(2) { display: none; } }
</style>
