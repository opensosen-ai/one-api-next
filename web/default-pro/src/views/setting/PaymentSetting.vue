<!--
  PaymentSetting 支付设置页：配置易支付（EZFP）V2 通道（微信 / 支付宝）与银行转账。

  版本: v0.0.25
  日期: 2026-12-14
  作者: opencode
-->
<template>
  <div class="payment-setting-page">
    <a-spin :loading="loading" style="width: 100%">
      <div class="section">
        <h3>{{ $t('settingPage.payment.section') }}</h3>
        <p class="section-hint">{{ $t('settingPage.payment.hint') }}</p>

        <!-- 微信支付（经易支付） -->
        <a-form layout="vertical" class="setting-form">
          <a-form-item :label="$t('settingPage.payment.wechat')">
            <a-switch v-model="paymentSettings.wechat.enabled" @change="autoSavePayment('wechat', paymentSettings.wechat.enabled)" />
          </a-form-item>
          <template v-if="paymentSettings.wechat.enabled">
            <a-row :gutter="[16, 8]">
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.pid')"><a-input v-model="paymentSettings.wechat.config.pid" :placeholder="$t('settingPage.payment.pidPlaceholder')" /></a-form-item></a-col>
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.gateway')"><a-input v-model="paymentSettings.wechat.config.gateway" :placeholder="$t('settingPage.payment.gatewayPlaceholder')" /></a-form-item></a-col>
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.notifyUrl')"><a-input v-model="paymentSettings.wechat.config.notify_url" :placeholder="$t('settingPage.payment.wechatNotifyPlaceholder')" /></a-form-item></a-col>
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.returnUrl')"><a-input v-model="paymentSettings.wechat.config.return_url" :placeholder="$t('settingPage.payment.returnUrlPlaceholder')" /></a-form-item></a-col>
            </a-row>
            <a-form-item>
              <a-upload :custom-request="(opt) => uploadPaymentFile('wechat', opt, 'private_key_file')" :show-upload-list="false" accept=".pem,.key,.txt">
                <a-button>{{ $t('settingPage.payment.uploadMerchantPrivateKey') }}</a-button>
              </a-upload>
              <a-upload :custom-request="(opt) => uploadPaymentFile('wechat', opt, 'platform_public_key_file')" :show-upload-list="false" accept=".pem,.key,.txt" style="margin-left:12px">
                <a-button>{{ $t('settingPage.payment.uploadPlatformPublicKey') }}</a-button>
              </a-upload>
            </a-form-item>
            <a-form-item><a-button type="primary" @click="savePaymentMethod('wechat')">{{ $t('settingPage.payment.saveWechat') }}</a-button></a-form-item>
          </template>
        </a-form>

        <!-- 支付宝（经易支付） -->
        <a-form layout="vertical" class="setting-form" style="margin-top:24px">
          <a-form-item :label="$t('settingPage.payment.alipay')">
            <a-switch v-model="paymentSettings.alipay.enabled" @change="autoSavePayment('alipay', paymentSettings.alipay.enabled)" />
          </a-form-item>
          <template v-if="paymentSettings.alipay.enabled">
            <a-row :gutter="[16, 8]">
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.pid')"><a-input v-model="paymentSettings.alipay.config.pid" :placeholder="$t('settingPage.payment.pidPlaceholder')" /></a-form-item></a-col>
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.gateway')"><a-input v-model="paymentSettings.alipay.config.gateway" :placeholder="$t('settingPage.payment.gatewayPlaceholder')" /></a-form-item></a-col>
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.notifyUrl')"><a-input v-model="paymentSettings.alipay.config.notify_url" :placeholder="$t('settingPage.payment.alipayNotifyPlaceholder')" /></a-form-item></a-col>
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.returnUrl')"><a-input v-model="paymentSettings.alipay.config.return_url" :placeholder="$t('settingPage.payment.returnUrlPlaceholder')" /></a-form-item></a-col>
            </a-row>
            <a-form-item>
              <a-upload :custom-request="(opt) => uploadPaymentFile('alipay', opt, 'private_key_file')" :show-upload-list="false" accept=".pem,.key,.txt">
                <a-button>{{ $t('settingPage.payment.uploadMerchantPrivateKey') }}</a-button>
              </a-upload>
              <a-upload :custom-request="(opt) => uploadPaymentFile('alipay', opt, 'platform_public_key_file')" :show-upload-list="false" accept=".pem,.key,.txt" style="margin-left:12px">
                <a-button>{{ $t('settingPage.payment.uploadPlatformPublicKey') }}</a-button>
              </a-upload>
            </a-form-item>
            <a-form-item><a-button type="primary" @click="savePaymentMethod('alipay')">{{ $t('settingPage.payment.saveAlipay') }}</a-button></a-form-item>
          </template>
        </a-form>

        <!-- 银行转账 -->
        <a-form layout="vertical" class="setting-form" style="margin-top:24px">
          <a-form-item :label="$t('settingPage.payment.bank')">
            <a-switch v-model="paymentSettings.bank.enabled" @change="autoSavePayment('bank', paymentSettings.bank.enabled)" />
          </a-form-item>
          <template v-if="paymentSettings.bank.enabled">
            <a-row :gutter="[16, 8]">
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.accountName')"><a-input v-model="paymentSettings.bank.config.account_name" /></a-form-item></a-col>
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.accountNo')"><a-input v-model="paymentSettings.bank.config.account_no" /></a-form-item></a-col>
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.bankName')"><a-input v-model="paymentSettings.bank.config.bank_name" /></a-form-item></a-col>
              <a-col :span="12"><a-form-item :label="$t('settingPage.payment.notes')"><a-input v-model="paymentSettings.bank.config.notes" /></a-form-item></a-col>
            </a-row>
            <a-form-item><a-button type="primary" @click="savePaymentMethod('bank')">{{ $t('settingPage.payment.saveBank') }}</a-button></a-form-item>
          </template>
        </a-form>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import settingApi from '@/api/setting'

const { t } = useI18n()

const loading = ref(false)

// 微信 / 支付宝均通过易支付（EZFP）V2 通道，配置字段一致。
const ezfpDefaults = () => ({
  pid: '', private_key: '', private_key_file: '',
  platform_public_key: '', platform_public_key_file: '',
  notify_url: '', return_url: '', gateway: '', method: '', device: '',
})

const paymentSettings = reactive({
  wechat: { enabled: false, config: ezfpDefaults() },
  alipay: { enabled: false, config: ezfpDefaults() },
  bank:   { enabled: false, config: { account_name: '', account_no: '', bank_name: '', branch: '', notes: '' } },
})

async function loadPaymentSettings() {
  loading.value = true
  try {
    const res = await settingApi.getPayment()
    if (res?.data?.success && res.data.data) {
      for (const method of ['wechat', 'alipay', 'bank']) {
        const m = res.data.data[method + '_enabled']
        const c = res.data.data[method + '_config']
        if (m) paymentSettings[method].enabled = !!m.enabled
        if (c) paymentSettings[method].config = { ...paymentSettings[method].config, ...(c.config || {}) }
      }
    }
  } catch (e) {} finally { loading.value = false }
}

function buildPaymentFormData(method) {
  const fd = new FormData()
  fd.append('config', JSON.stringify({ enabled: paymentSettings[method].enabled, config: paymentSettings[method].config }))
  return fd
}

async function savePaymentMethod(method) {
  try {
    const fd = buildPaymentFormData(method)
    const res = await settingApi.putPaymentMethod(method, fd)
    if (res?.data?.success) Message.success(t('settingPage.payment.saved'))
    else Message.error(res?.data?.message || t('settingPage.payment.saveFailed'))
  } catch (e) { Message.error(e.response?.data?.message || t('settingPage.payment.saveFailed')) }
}

async function autoSavePayment(method, enabled) {
  // Just persist the enabled flag immediately so the toggle is durable
  // even if the user closes the page before clicking Save.
  try {
    const fd = new FormData()
    paymentSettings[method].config = { ...paymentSettings[method].config }
    fd.append('config', JSON.stringify({ enabled, config: paymentSettings[method].config }))
    await settingApi.putPaymentMethod(method, fd)
  } catch (e) { /* non-fatal */ }
}

async function uploadPaymentFile(method, opt, field) {
  const file = opt.fileItem?.file || opt.file
  if (!file) { Message.error(t('settingPage.payment.noFile')); return }
  const fd = new FormData()
  fd.append('config', JSON.stringify({ enabled: paymentSettings[method].enabled, config: paymentSettings[method].config }))
  fd.append(field || 'private_key_file', file)
  try {
    const { data } = await settingApi.putPaymentMethod(method, fd)
    if (data.success) {
      Message.success(t('settingPage.payment.uploadSuccess'))
      loadPaymentSettings()
    } else {
      Message.error(data.message || t('settingPage.payment.uploadFailed'))
    }
  } catch (e) { Message.error(t('settingPage.payment.uploadFailed')) }
}

onMounted(() => { loadPaymentSettings() })
</script>

<style scoped>
.payment-setting-page { padding: 0 4px; }
.section h3 { font-size: 16px; font-weight: 600; color: var(--color-text-1); margin-bottom: 20px; padding: 0; }
.section-hint { color: var(--color-text-3); font-size: 13px; margin: -10px 0 16px; }
.setting-form { width: 100%; }
</style>
