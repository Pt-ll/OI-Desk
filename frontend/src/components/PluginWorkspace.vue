<script lang="ts" setup>
import { onMounted, ref } from 'vue'
import { ListPlugins, SetPluginEnabled } from '../../wailsjs/go/main/App'
import type { plugins } from '../../wailsjs/go/models'
const installed = ref<plugins.Record[]>([]); const selected = ref<plugins.Record | null>(null); const loading = ref(true); const error = ref('')
async function refresh() { loading.value = true; try { installed.value = await ListPlugins(); if (!selected.value && installed.value.length) selected.value = installed.value[0] } catch (err) { error.value = err instanceof Error ? err.message : '无法读取插件列表' } finally { loading.value = false } }
async function toggle(plugin: plugins.Record) { await SetPluginEnabled(plugin.PluginID, !plugin.Enabled); await refresh(); selected.value = installed.value.find((item) => item.PluginID === plugin.PluginID) ?? null }
onMounted(refresh)
</script>
<template>
  <section class="plugin-workspace" data-testid="plugin-workspace">
      <div class="plugin-list"><div class="plugin-list-head"><span class="eyebrow">Installed plugins</span><button type="button" @click="refresh">刷新</button></div><p v-if="loading" class="muted">读取插件…</p><p v-else-if="error" class="muted">{{ error }}</p><p v-else-if="!installed.length" class="muted">还没有安装插件。Phase 2 的安装 API 已就绪。</p><button v-for="plugin in installed" v-else :key="plugin.PluginID" type="button" class="plugin-entry" :class="{ selected: selected?.PluginID === plugin.PluginID }" @click="selected = plugin"><strong>{{ plugin.PluginID }}</strong><small>v{{ plugin.Version }} · {{ plugin.Enabled ? '已启用' : '已禁用' }}</small></button></div>
    <div class="plugin-frame-wrap"><div v-if="selected?.Enabled" class="plugin-frame-label">{{ selected.PluginID }} · sandboxed iframe</div><iframe v-if="selected?.Enabled" :src="`/plugins/${selected.PluginID}/index.html`" :title="selected.PluginID" sandbox="allow-scripts" /><div v-else class="plugin-empty"><strong>插件工作区</strong><span>选择一个已启用插件开始运行。</span></div><button v-if="selected" type="button" class="plugin-toggle" @click="toggle(selected)">{{ selected.Enabled ? '禁用插件' : '启用插件' }}</button></div>
  </section>
</template>
