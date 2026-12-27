<script lang="ts" setup>
import { onMounted, ref } from 'vue'
import { ListAIProviders, SaveAIProvider } from '../../wailsjs/go/main/App'
import type { ai } from '../../wailsjs/go/models'
const providers=ref<ai.ProviderConfig[]>([]); const name=ref(''); const baseURL=ref('http://localhost:11434/v1'); const providerType=ref('openai-compatible'); const message=ref('')
async function refresh(){try{providers.value=await ListAIProviders()}catch(error){message.value=error instanceof Error?error.message:'无法读取 Provider'}}
async function save(){try{await SaveAIProvider({ID:name.value.toLowerCase().replace(/[^a-z0-9]+/g,'-'),Name:name.value,ProviderType:providerType.value,BaseURL:baseURL.value,APIMode:'chat-completions',CredentialRef:'',Enabled:true,ConfigJSON:'{}'});message.value='Provider 已保存';await refresh()}catch(error){message.value=error instanceof Error?error.message:'保存失败'}}
onMounted(refresh)
</script>
<template><section class="ai-settings" data-testid="ai-settings"><div class="settings-card"><span class="eyebrow">AI Providers</span><h2>Provider 配置</h2><p class="muted">API Key 只存系统密钥环，前端只保存凭据引用。</p><input v-model="name" placeholder="Provider 名称"><input v-model="baseURL" placeholder="Base URL"><button type="button" @click="save">保存 Provider</button><span v-if="message">{{ message }}</span></div><div class="settings-card"><h3>已配置 Provider</h3><p v-if="!providers.length" class="muted">暂无 Provider</p><ul><li v-for="provider in providers" :key="provider.ID">{{ provider.Name }} · {{ provider.BaseURL }} · {{ provider.Enabled?'启用':'禁用' }}</li></ul></div></section></template>
