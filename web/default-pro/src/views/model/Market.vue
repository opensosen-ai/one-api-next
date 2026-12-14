<!--
  ModelMarket 模型广场：登录用户只读浏览站点内所有已启用模型及其定价。

  版本: v0.0.25
  日期: 2026-12-14
  作者: opencode
-->
<template>
  <div class="model-market-page">
    <div class="page-header">
      <h2>{{ $t('modelMarketPage.title') }}</h2>
      <p class="page-subtitle">{{ $t('modelMarketPage.subtitle') }}</p>
    </div>

    <a-spin :loading="loading" style="width: 100%">
      <a-input-search
        v-model="keyword"
        :placeholder="$t('modelMarketPage.searchPlaceholder')"
        allow-clear
        style="max-width: 320px; margin-bottom: 16px"
      />

      <a-table
        row-key="model_name"
        :columns="columns"
        :data="filteredModels"
        :pagination="{ pageSize: 20, showTotal: true }"
        size="medium"
        :scroll="scroll"
      >
        <template #billing="{ record }">
          <a-tag :color="record.billing_type === 'token' ? 'blue' : 'green'" size="small">
            {{ record.billing_type === 'token' ? $t('modelMarketPage.billingToken') : $t('modelMarketPage.billingRequest') }}
          </a-tag>
        </template>
        <template #price="{ record }">
          <span v-if="record.billing_type === 'per_request'">{{ fmt(record.per_request_price) }}</span>
          <span v-else>—</span>
        </template>
        <template #inputPrice="{ record }">
          <span v-if="record.billing_type === 'token'">{{ fmt(record.input_price) }}</span>
          <span v-else>—</span>
        </template>
        <template #outputPrice="{ record }">
          <span v-if="record.billing_type === 'token'">{{ fmt(record.output_price) }}</span>
          <span v-else>—</span>
        </template>
        <template #cachedPrice="{ record }">
          <span v-if="record.billing_type === 'token' && record.cached_price > 0">{{ fmt(record.cached_price) }}</span>
          <span v-else>—</span>
        </template>
      </a-table>

      <a-empty v-if="!loading && filteredModels.length === 0" :description="$t('modelMarketPage.empty')" />
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import api from '@/api'

const { t } = useI18n()

const loading = ref(false)
const keyword = ref('')
const models = ref([])

const columns = computed(() => [
  { title: t('modelMarketPage.colModel'), dataIndex: 'model_name' },
  { title: t('modelMarketPage.colInputPrice'), slotName: 'inputPrice', width: 150 },
  { title: t('modelMarketPage.colOutputPrice'), slotName: 'outputPrice', width: 150 },
  { title: t('modelMarketPage.colCachedPrice'), slotName: 'cachedPrice', width: 150 },
  { title: t('modelMarketPage.colRequestPrice'), slotName: 'price', width: 150 },
  { title: t('modelMarketPage.colBilling'), slotName: 'billing', width: 110 },
])
const scroll = { x: 980 }

// 价格单位为「每 1M tokens 人民币元」；按次计费为「每次人民币元」。
// 货币符号使用全角 ￥（U+FFE5）。
const fmt = (v) => (typeof v === 'number' ? `￥${v}` : '—')

const filteredModels = computed(() => {
  const k = keyword.value.trim().toLowerCase()
  if (!k) return models.value
  return models.value.filter((m) => m.model_name.toLowerCase().includes(k))
})

async function loadModels() {
  loading.value = true
  try {
    const { data } = await api.get('/api/model_market')
    models.value = Array.isArray(data?.data) ? data.data : []
  } catch (e) {
    models.value = []
  } finally {
    loading.value = false
  }
}

onMounted(() => { loadModels() })
</script>

<style scoped>
.model-market-page { padding: 4px 0; }
.page-header { margin-bottom: 20px; }
.page-header h2 { font-size: 20px; font-weight: 600; color: var(--color-text-1); margin: 0 0 6px; }
.page-subtitle { color: var(--color-text-3); font-size: 13px; margin: 0; }
</style>
