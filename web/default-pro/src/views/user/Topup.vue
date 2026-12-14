<!--
  Topup 充值页：用户自助选择金额与支付方式，下单后展示支付二维码。
  Top-up page: pick an amount and pay method, then show the payment QR code.

  版本: v0.0.25
  日期: 2026-12-14
  作者: opencode
-->
<template>
  <div class="topup-page">
    <div class="page-header">
      <h2>{{ $t('topupPage.title') }}</h2>
      <p class="page-subtitle">{{ $t('topupPage.subtitle') }}</p>
    </div>

    <a-spin :loading="loading" style="width: 100%">
      <!-- 未开启充值 / 无可用配置 -->
      <a-result
        v-if="!loading && !usable"
        status="warning"
        :title="$t('topupPage.unavailableTitle')"
        :subtitle="unavailableHint"
      />

      <div v-else class="topup-card">
        <!-- 金额选择 -->
        <div class="topup-section">
          <div class="section-label">{{ $t('topupModalPage.selectAmount') }}</div>
          <div class="preset-grid">
            <button
              v-for="(p, idx) in presets"
              :key="idx"
              type="button"
              class="preset-chip"
              :class="{ active: selectedIdx === idx }"
              @click="selectPreset(idx)"
            >
              <span class="preset-amount">¥{{ p.amount }}</span>
              <span class="preset-bonus">{{ $t('topupModalPage.credit', { n: formatYuan(p.bonus_quota) }) }}</span>
            </button>
            <button
              v-if="allowCustom"
              type="button"
              class="preset-chip preset-custom"
              :class="{ active: selectedIdx === CUSTOM_IDX }"
              @click="selectCustom"
            >
              <span class="preset-amount">{{ $t('topupModalPage.custom') }}</span>
              <span class="preset-bonus">{{ $t('topupModalPage.inputAmount') }}</span>
            </button>
          </div>
        </div>

        <!-- 自定义金额输入 -->
        <div v-if="isCustomSelected" class="topup-section">
          <a-input-number
            v-model="customAmount"
            :min="0.01"
            :step="1"
            :precision="2"
            :placeholder="$t('topupModalPage.amountPlaceholder')"
            size="large"
            style="width: 100%"
            @change="onCustomChange"
          />
          <div class="section-hint">{{ $t('topupModalPage.willReceive', { n: formatYuan(customAmount) }) }}</div>
        </div>

        <!-- 支付方式 -->
        <div class="topup-section">
          <div class="section-label">{{ $t('topupModalPage.payMethod') }}</div>
          <div class="pay-picker-list">
            <button
              v-for="m in availableMethods"
              :key="m.name"
              type="button"
              class="pay-picker-item"
              :class="[m.name, { active: selectedPayMethod === m.name }]"
              @click="selectedPayMethod = m.name"
            >
              <component :is="iconOf(m.name)" :size="26" class="pay-picker-icon" />
              <span class="pay-picker-name">{{ m.label }}</span>
              <span v-if="selectedPayMethod === m.name" class="pay-picker-check">✓</span>
            </button>
            <div v-if="availableMethods.length === 0" class="pay-picker-empty">
              {{ $t('topupModalPage.noPayMethods') }}
            </div>
          </div>
        </div>

        <div class="topup-summary">
          <span>{{ $t('topupModalPage.payAmount') }}</span>
          <span class="summary-amount">¥{{ formatAmount(finalPayAmount) }}</span>
        </div>

        <div class="topup-actions">
          <a-button type="primary" size="large" long :loading="submitting" :disabled="!canSubmit" @click="onConfirm">
            {{ $t('topupModalPage.confirm') }}
          </a-button>
        </div>
      </div>
    </a-spin>

    <!-- 支付二维码弹窗 -->
    <a-modal
      v-model:visible="qrVisible"
      :footer="false"
      :mask-closable="true"
      :title="qrTitle"
      width="420px"
      class="payment-modal"
    >
      <div class="payment-modal-body">
        <div class="qrcode-wrap">
          <img v-if="qrcodeDataUrl" :src="qrcodeDataUrl" :alt="$t('topupPage.qrAlt')" class="qrcode-img" />
          <div v-else class="qrcode-loading">{{ $t('topupPage.generatingQr') }}</div>
        </div>
        <div class="payment-tip">{{ qrTip }}</div>
        <div class="payment-order-info">
          <div class="payment-info-row">
            <span>{{ $t('topupPage.amountLabel') }}</span>
            <span class="payment-info-price">¥{{ qrAmount }}</span>
          </div>
        </div>
        <div class="payment-actions">
          <a-button long @click="qrVisible = false">{{ $t('common.close') }}</a-button>
        </div>
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { IconWechatpay, IconAlipayCircle, IconSafe } from '@arco-design/web-vue/es/icon'
import QRCode from 'qrcode'
import topupApi from '@/api/topup'
import paymentApi from '@/api/payment'
import { formatAmount } from '@/utils/topup'
import { formatYuan } from '@/utils/quota'

const { t } = useI18n()

const CUSTOM_IDX = -1
const loading = ref(true)
const submitting = ref(false)
const enabled = ref(false)
const allowCustom = ref(false)
const presets = ref([])
const selectedIdx = ref(0)
const customAmount = ref(null)
const selectedPayMethod = ref('')
const availableMethods = ref([])

const qrVisible = ref(false)
const qrcodeDataUrl = ref('')
const qrTitle = ref('')
const qrTip = ref('')
const qrAmount = ref(0)

const usable = computed(() => {
  if (!enabled.value) return false
  return presets.value.length > 0 || allowCustom.value
})

const unavailableHint = computed(() =>
  enabled.value ? t('topupPage.noAmountConfigured') : t('topupPage.disabledHint')
)

const isCustomSelected = computed(() => selectedIdx.value === CUSTOM_IDX)

const canSubmit = computed(() => {
  if (!selectedPayMethod.value) return false
  if (isCustomSelected.value) return customAmount.value && Number(customAmount.value) > 0
  return selectedIdx.value >= 0 && presets.value.length > 0
})

const finalPayAmount = computed(() => {
  if (isCustomSelected.value) {
    return customAmount.value && Number(customAmount.value) > 0 ? Number(customAmount.value) : 0
  }
  if (selectedIdx.value >= 0 && presets.value[selectedIdx.value]) {
    return presets.value[selectedIdx.value].amount
  }
  return 0
})

function selectPreset(idx) {
  selectedIdx.value = idx
  customAmount.value = null
}
function selectCustom() {
  selectedIdx.value = CUSTOM_IDX
}
function onCustomChange() {
  if (customAmount.value && Number(customAmount.value) > 0) selectedIdx.value = CUSTOM_IDX
}
function iconOf(name) {
  if (name === 'wechat') return IconWechatpay
  if (name === 'alipay') return IconAlipayCircle
  return IconSafe
}

async function loadSettings() {
  loading.value = true
  try {
    // 用户可读的充值设置（不含支付密钥）
    const { data } = await topupApi.settings()
    const d = data?.data || {}
    enabled.value = !!d.enabled
    allowCustom.value = !!d.allow_custom
    presets.value = Array.isArray(d.presets) ? d.presets : []
    // 默认选中第一个 preset；无 preset 时进入自定义模式
    selectedIdx.value = presets.value.length > 0 ? 0 : CUSTOM_IDX
  } catch (e) {
    enabled.value = false
  }
  try {
    const { data } = await paymentApi.status()
    const d = data?.data || {}
    availableMethods.value = (d.methods || []).filter((m) => m.enabled && ['wechat', 'alipay'].includes(m.name))
    if (availableMethods.value.length > 0) selectedPayMethod.value = availableMethods.value[0].name
  } catch (e) {
    availableMethods.value = []
  }
  loading.value = false
}

async function openQr(url, payMethod, amount) {
  qrTitle.value = payMethod === 'alipay' ? t('ordersPage.alipayScanTitle') : t('ordersPage.wechatScanTitle')
  qrTip.value = payMethod === 'alipay' ? t('ordersPage.alipayScanTip') : t('ordersPage.wechatScanTip')
  qrAmount.value = amount
  qrcodeDataUrl.value = ''
  try {
    qrcodeDataUrl.value = await QRCode.toDataURL(url, {
      width: 220,
      margin: 2,
      color: { dark: '#000000', light: '#ffffff' },
    })
  } catch (e) {
    qrcodeDataUrl.value = ''
  }
  qrVisible.value = true
}

async function onConfirm() {
  if (!canSubmit.value) return
  submitting.value = true
  try {
    const payload = { pay_method: selectedPayMethod.value }
    if (isCustomSelected.value) {
      payload.amount = Number(customAmount.value)
    } else if (selectedIdx.value >= 0 && presets.value[selectedIdx.value]) {
      payload.preset_amount = presets.value[selectedIdx.value].amount
    }
    const res = await topupApi.createOrder(payload)
    const data = res?.data
    if (!data?.success) {
      Message.error(data?.message || t('topupModalPage.orderFailed'))
      return
    }
    const pay = data?.pay || {}
    const url = pay.pay_url || pay.qr_code
    if (pay.status === 'success' && url) {
      await openQr(url, selectedPayMethod.value, data.amount)
    } else if (pay.status === 'success' && pay.note) {
      Message.info(pay.note)
    } else if (pay.status === 'warning') {
      Message.error(pay.warning || t('topupModalPage.payInitFailed'))
    } else {
      Message.success(t('topupPage.orderCreated'))
    }
  } catch (e) {
    Message.error(e.response?.data?.message || e.message || t('topupModalPage.orderFailed'))
  } finally {
    submitting.value = false
  }
}

onMounted(loadSettings)
</script>

<style scoped>
.topup-page { padding: 4px 0; max-width: 720px; }
.page-header { margin-bottom: 20px; }
.page-header h2 { font-size: 20px; font-weight: 600; color: var(--color-text-1); margin: 0 0 6px; }
.page-subtitle { color: var(--color-text-3); font-size: 13px; margin: 0; }
.topup-card { background: var(--color-bg-2); border: 1px solid var(--color-border-2); border-radius: 10px; padding: 24px; }
.topup-section { margin-bottom: 22px; }
.section-label { font-size: 14px; font-weight: 500; color: var(--color-text-1); margin-bottom: 10px; }
.section-hint { color: var(--color-text-3); font-size: 12px; margin-top: 6px; }
.preset-grid { display: flex; flex-wrap: wrap; gap: 10px; }
.preset-chip { display: flex; flex-direction: column; align-items: center; gap: 2px; min-width: 108px; padding: 10px 14px; border: 1px solid var(--color-border-2); border-radius: 8px; background: var(--color-bg-2); cursor: pointer; transition: all .15s; }
.preset-chip:hover { border-color: rgb(var(--primary-6)); }
.preset-chip.active { border-color: rgb(var(--primary-6)); background: var(--color-primary-light-1); }
.preset-amount { font-size: 16px; font-weight: 600; color: var(--color-text-1); }
.preset-bonus { font-size: 12px; color: var(--color-text-3); }
.pay-picker-list { display: flex; flex-wrap: wrap; gap: 10px; }
.pay-picker-item { display: flex; align-items: center; gap: 8px; padding: 10px 16px; border: 1px solid var(--color-border-2); border-radius: 8px; background: var(--color-bg-2); cursor: pointer; transition: all .15s; }
.pay-picker-item:hover { border-color: rgb(var(--primary-6)); }
.pay-picker-item.active { border-color: rgb(var(--primary-6)); background: var(--color-primary-light-1); }
.pay-picker-item.wechat .pay-picker-icon { color: #07C160; }
.pay-picker-item.alipay .pay-picker-icon { color: #1677FF; }
.pay-picker-name { font-size: 14px; color: var(--color-text-1); }
.pay-picker-check { color: rgb(var(--primary-6)); font-weight: 600; }
.pay-picker-empty { color: var(--color-text-3); font-size: 13px; }
.topup-summary { display: flex; justify-content: space-between; align-items: center; padding: 14px 0; border-top: 1px solid var(--color-border-1); margin-bottom: 8px; }
.summary-amount { font-size: 20px; font-weight: 700; color: rgb(var(--danger-6)); }
.topup-actions { margin-top: 8px; }
.payment-modal-body { text-align: center; }
.qrcode-wrap { display: flex; justify-content: center; align-items: center; min-height: 220px; margin-bottom: 12px; }
.qrcode-img { width: 220px; height: 220px; }
.qrcode-loading { color: var(--color-text-3); font-size: 13px; }
.payment-tip { font-size: 14px; color: var(--color-text-1); margin-bottom: 4px; }
.payment-order-info { margin: 16px 0; }
.payment-info-row { display: flex; justify-content: space-between; padding: 6px 0; font-size: 14px; color: var(--color-text-2); }
.payment-info-price { font-weight: 600; color: rgb(var(--danger-6)); }
</style>
