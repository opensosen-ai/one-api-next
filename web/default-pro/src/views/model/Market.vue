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
      <div class="filter-row">
        <div class="vendor-tabs" role="tablist">
          <button
            v-for="v in vendors"
            :key="v"
            type="button"
            class="vendor-tab"
            :class="{ active: selectedVendor === v }"
            @click="selectVendor(v)"
          >
            {{ v }}
          </button>
        </div>
        <a-input-search
          v-model="keyword"
          :placeholder="$t('modelMarketPage.searchPlaceholder')"
          allow-clear
          style="max-width: 320px"
        />
      </div>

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
// 厂商筛选：顶部一排按钮，必须选中一个厂商（默认选中第一个）。
const selectedVendor = ref('')

// 厂商列表来自后端返回的 vendor 字段（模型名 `厂商/模型` 的厂商前缀），去重排序。
const vendors = computed(() => {
  const set = new Set()
  for (const m of models.value) {
    if (m.vendor) set.add(m.vendor)
  }
  return Array.from(set).sort((a, b) => a.localeCompare(b))
})

// 选择厂商（点击即切换，不能取消到空）。
function selectVendor(v) {
  selectedVendor.value = v
}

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
  // 必须选中厂商才展示列表；未选中时返回空，避免出现「全部厂商」视图。
  if (!selectedVendor.value) return []
  const k = keyword.value.trim().toLowerCase()
  return models.value.filter((m) => {
    if (m.vendor !== selectedVendor.value) return false
    if (k && !m.model_name.toLowerCase().includes(k)) return false
    return true
  })
})

async function loadModels() {
  loading.value = true
  try {
    const { data } = await api.get('/api/model_market')
    models.value = Array.isArray(data?.data) ? data.data : []
    // 默认选中第一个厂商，保证「必须选择厂商」且首次进入即有内容。
    if (!selectedVendor.value && vendors.value.length > 0) {
      selectedVendor.value = vendors.value[0]
    }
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
.filter-row { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; margin-bottom: 16px; }
.vendor-tabs { display: flex; flex-wrap: wrap; gap: 8px; flex: 1 1 100%; }
.vendor-tab { padding: 5px 14px; border: 1px solid var(--color-border-2); border-radius: 999px; background: var(--color-bg-2); color: var(--color-text-2); font-size: 13px; cursor: pointer; transition: all .15s; line-height: 20px; }
.vendor-tab:hover { border-color: rgb(var(--primary-6)); color: rgb(var(--primary-6)); }
.vendor-tab.active { border-color: rgb(var(--primary-6)); background: var(--color-primary-light-1); color: rgb(var(--primary-6)); font-weight: 600; }
</style>
