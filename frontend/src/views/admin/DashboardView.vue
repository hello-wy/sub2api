<template>
  <AppLayout>
    <ScrollablePageLayout>
      <div class="dashboard-page">
      <div v-if="loading" class="dashboard-state dashboard-state--loading">
        <LoadingSpinner />
      </div>

      <template v-else-if="stats">
        <header class="dashboard-header">
          <div>
            <h1>{{ greeting }}，{{ displayName }} <span aria-hidden="true">👋</span></h1>
            <p>这里是 SolidAPI 平台今日的运行概览</p>
          </div>
          <div class="dashboard-actions">
            <DashboardRangeSelect v-model="timeRange" :options="rangeOptions" @change="applyTimeRange" />
            <button type="button" class="refresh-button" :disabled="chartsLoading || dailyTrendLoading || paymentStatsLoading" @click="loadDashboard">
              <Icon name="refresh" size="sm" :class="chartsLoading || dailyTrendLoading || paymentStatsLoading ? 'animate-spin' : ''" />
              刷新
            </button>
          </div>
        </header>

        <section class="hero-metrics" aria-label="今日核心指标">
          <article
            class="hero-card hero-card--primary"
            @pointermove="updatePrimaryCardSpotlight"
            @pointerleave="hidePrimaryCardSpotlight"
          >
            <span>今日 Token 消耗</span>
            <strong>{{ formatTokens(stats.today_tokens) }}</strong>
            <small class="cost-breakdown" aria-label="今日消费折合人民币及美元计价费用">
              <span class="cost-breakdown__actual" :title="consumptionRevenueHint">消费折合 {{ consumptionRevenueLabel }}</span>
              <span class="cost-breakdown__credits" title="当日从用户余额或套餐中实际扣除的美元计价额度">扣费 ${{ formatCost(stats.today_actual_cost) }}</span>
              <span class="cost-breakdown__account">成本 ${{ formatCost(stats.today_account_cost) }}</span>
              <span class="cost-breakdown__standard">标准 ${{ formatCost(stats.today_cost) }}</span>
              <router-link class="cost-breakdown__link" :to="{ path: '/admin/business-analytics', query: { start_date: formatLocalDate(new Date()), end_date: formatLocalDate(new Date()) } }">折算明细 →</router-link>
            </small>
          </article>

          <article class="hero-card">
            <span>今日 API 调用</span>
            <strong>{{ formatNumber(stats.today_requests) }}</strong>
            <small>累计 {{ formatNumber(stats.total_requests) }} 次</small>
          </article>

          <article class="hero-card">
            <span title="今日支付订单实收金额，包含尚未消费的充值和套餐预收款">今日收款</span>
            <strong>{{ paymentStats ? formatPaymentRevenue(paymentStats) : '—' }}</strong>
            <small>{{ paymentStats ? `今日订单 ${formatNumber(paymentStats.today_count)}` : '支付数据暂时无法加载' }}</small>
          </article>
        </section>

        <section class="operation-strip" aria-label="平台运行指标">
          <div class="strip-item">
            <span class="strip-icon"><Icon name="key" size="md" /></span>
            <p>API Keys<strong>{{ formatNumber(stats.total_api_keys) }}</strong><small>{{ formatNumber(stats.active_api_keys) }} 已启用</small></p>
          </div>
          <div class="strip-item">
            <span class="strip-icon"><Icon name="server" size="md" /></span>
            <p>账号池<strong>{{ formatNumber(stats.total_accounts) }}</strong><small>{{ formatNumber(stats.normal_accounts) }} 正常</small></p>
          </div>
          <div class="strip-item">
            <span class="strip-icon"><Icon name="users" size="md" /></span>
            <p>活跃用户<strong>{{ formatNumber(stats.active_users) }}</strong><small>累计 {{ formatNumber(stats.total_users) }}</small></p>
          </div>
          <div class="strip-item">
            <span class="strip-icon"><Icon name="bolt" size="md" /></span>
            <p>实时 RPM<strong>{{ formatNumber(stats.rpm) }}</strong><small>近 5 分钟平均</small></p>
          </div>
          <div class="strip-item">
            <span class="strip-icon"><Icon name="bolt" size="md" /></span>
            <p>实时 TPM<strong>{{ formatNumber(stats.tpm) }}</strong><small>近 5 分钟平均</small></p>
          </div>
          <div class="strip-item">
            <span class="strip-icon"><Icon name="clock" size="md" /></span>
            <p>平均响应<strong>{{ formatDuration(stats.average_duration_ms) }}</strong><small>系统请求耗时</small></p>
          </div>
        </section>

        <section class="dashboard-grid">
          <article class="dashboard-card trend-card">
            <div class="card-heading">
              <div><h2>Token 使用趋势</h2><p>按选定时间范围汇总的平台 Token 用量</p></div>
            </div>
            <TokenUsageTrend :trend-data="trendData" :loading="chartsLoading" embedded />
          </article>

          <article class="dashboard-card distribution-card">
            <div class="card-heading">
              <div><h2>模型使用分布</h2><p>{{ rangeLabel }} · 按 Token 使用量排序</p></div>
              <router-link to="/admin/usage">查看更多</router-link>
            </div>
            <div v-if="modelStats.length" class="model-list">
              <div v-for="model in modelStats.slice(0, 4)" :key="model.model" class="model-row">
                <div><strong>{{ model.model }}</strong><span><i :style="{ width: `${modelWidth(model.total_tokens)}%` }" /></span></div>
                <em>{{ modelPercent(model.total_tokens) }}</em><b>{{ formatTokens(model.total_tokens) }}</b>
              </div>
            </div>
            <div v-else class="compact-empty">该时间范围暂无模型使用数据</div>
          </article>

          <article class="dashboard-card recent-card">
            <div class="card-heading">
              <div><h2>高用量用户（Top 6）</h2><p>{{ rangeLabel }} · 按实际费用排序</p></div>
              <router-link to="/admin/usage">查看全部</router-link>
            </div>
            <div v-if="rankingLoading" class="compact-loading"><LoadingSpinner size="sm" /></div>
            <div v-else-if="rankingItems.length" class="recent-list">
              <button v-for="(item, index) in rankingItems.slice(0, 6)" :key="item.user_id" type="button" class="recent-row" @click="goToUserUsage(item.user_id)">
                <span class="model-mark">{{ index + 1 }}</span><strong :title="getUserLabel(item)">{{ getUserLabel(item) }}</strong><span>{{ formatTokens(item.tokens) }}</span><time>¥{{ formatCost(item.actual_cost) }}</time>
              </button>
            </div>
            <div v-else class="compact-empty">该时间范围暂无用户使用数据</div>
          </article>
        </section>

        <section class="dashboard-trends-row" aria-label="每日 Token 与用户使用趋势">
          <article class="dashboard-card daily-token-trend-card" aria-labelledby="daily-token-trend-title">
            <div class="card-heading">
              <div>
                <h2 id="daily-token-trend-title">每日 Token 使用趋势</h2>
                <p>近 30 天的平台 Token 总量与充值金额，按天汇总</p>
              </div>
            </div>
            <TokenUsageTrend :trend-data="dailyTrendData" :loading="dailyTrendLoading || paymentStatsLoading" :total-only="true" :recharge-series="paymentStats?.daily_series || []" :recharge-currency="paymentStats?.currency" embedded />
          </article>

          <article class="dashboard-card user-trend-card" aria-labelledby="user-trend-title">
            <div class="card-heading">
              <div>
                <h2 id="user-trend-title">用户使用趋势（Top 10）</h2>
                <p>选定时间范围内 Top 10 用户的每日 Token 用量</p>
              </div>
            </div>
            <UserUsageTrend :trend-data="userTrend" :loading="chartsLoading" />
          </article>
        </section>
      </template>

      <div v-else class="dashboard-state dashboard-state--error">
        <strong>仪表盘数据暂时无法加载</strong><span>请检查网络后重试。</span><button type="button" class="refresh-button" @click="loadDashboard"><Icon name="refresh" size="sm" />重新加载</button>
      </div>
    </div>
    </ScrollablePageLayout>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { adminAPI } from '@/api/admin'
import { adminPaymentAPI } from '@/api/admin/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import ScrollablePageLayout from '@/components/layout/ScrollablePageLayout.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'
import DashboardRangeSelect, { type DashboardTimeRange } from '@/components/dashboard/DashboardRangeSelect.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import UserUsageTrend from '@/components/charts/UserUsageTrend.vue'
import { useAuthStore } from '@/stores/auth'
import type { DashboardStats, ModelStat, TrendDataPoint, UserSpendingRankingItem, UserUsageTrendPoint } from '@/types'
import type { DashboardStats as PaymentDashboardStats } from '@/types/payment'

const router = useRouter()
const authStore = useAuthStore()
const stats = ref<DashboardStats | null>(null)
const loading = ref(false)
const chartsLoading = ref(false)
const consumptionRevenue = ref<DashboardStats['today_consumption_revenue']>(null)
const consumptionRevenueLoading = ref(false)
const consumptionRevenueFailed = ref(false)
let consumptionRevenueDate = ''
const dailyTrendLoading = ref(false)
const rankingLoading = ref(false)
const paymentStatsLoading = ref(false)
const trendData = ref<TrendDataPoint[]>([])
const dailyTrendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const userTrend = ref<UserUsageTrendPoint[]>([])
const rankingItems = ref<UserSpendingRankingItem[]>([])
const paymentStats = ref<PaymentDashboardStats | null>(null)

const formatLocalDate = (date: Date) => `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
const timeRange = ref<DashboardTimeRange>('today')
const rangeOptions: Array<{ value: DashboardTimeRange; label: string }> = [{ value: 'today', label: '今日' }, { value: '7d', label: '最近 7 天' }, { value: '30d', label: '最近 30 天' }]
const rangeLabel = computed(() => rangeOptions.find(option => option.value === timeRange.value)?.label || '')
const endDate = ref('')
const startDate = ref('')
const granularity = computed<'hour' | 'day'>(() => timeRange.value === 'today' ? 'hour' : 'day')
const maxModelTokens = computed(() => Math.max(...modelStats.value.map((item) => item.total_tokens), 1))
const totalModelTokens = computed(() => modelStats.value.reduce((total, item) => total + item.total_tokens, 0))
const displayName = computed(() => authStore.user?.username || authStore.user?.email?.split('@')[0] || '管理员')
const greeting = computed(() => {
  const hour = new Date().getHours()
  if (hour < 6) return '夜深了'
  if (hour < 12) return '早上好'
  if (hour < 18) return '下午好'
  return '晚上好'
})
const modelWidth = (tokens: number) => tokens > 0 ? (tokens / maxModelTokens.value) * 100 : 0
const modelPercent = (tokens: number) => totalModelTokens.value > 0 ? `${Math.round((tokens / totalModelTokens.value) * 100)}%` : '0%'
const formatNumber = (value: number) => Number(value || 0).toLocaleString()
const formatTokens = (value: number) => value >= 1_000_000_000 ? `${(value / 1_000_000_000).toFixed(2)}B` : value >= 1_000_000 ? `${(value / 1_000_000).toFixed(2)}M` : value >= 1_000 ? `${(value / 1_000).toFixed(1)}K` : formatNumber(value)
const formatCost = (value: number) => Number(value || 0).toFixed(2)
const consumptionRevenueLabel = computed(() => {
  const revenue = consumptionRevenue.value
  if (!revenue) return consumptionRevenueLoading.value ? '计算中…' : '暂不可用'
  const partial = Number(revenue.unpriced_credits) > 0 ? '（部分）' : ''
  return `¥${formatCost(Number(revenue.total_cny))}${partial}${consumptionRevenueFailed.value ? '（上次结果）' : ''}`
})
const consumptionRevenueHint = computed(() => {
  const revenue = consumptionRevenue.value
  if (!revenue) return consumptionRevenueLoading.value ? '正在计算人民币折合金额。' : '人民币折算暂不可用，请稍后刷新。'
  const pending = Number(revenue.unpriced_credits) > 0 ? `；另有 $${formatCost(Number(revenue.unpriced_credits))} 缺少订单或整期额度依据，未计入` : ''
  return `消费等效价值估算：余额 ¥${formatCost(Number(revenue.balance_cny))}，套餐 ¥${formatCost(Number(revenue.subscription_cny))}。余额按用户历史充值实付/到账额度加权均价；套餐按实付/整期额度折算并封顶。独立赠送余额未逐笔区分；套餐额度采用当前分组配置。与今日收款不等同${pending}。`
})
const formatDuration = (value: number) => value >= 1000 ? `${(value / 1000).toFixed(2)}s` : `${Math.round(value || 0)}ms`
const formatPaymentRevenue = (paymentDashboard: PaymentDashboardStats) => {
  const amounts = Object.entries(paymentDashboard.today_amount).sort(([left], [right]) => left.localeCompare(right))
  if (amounts.length === 0) return new Intl.NumberFormat(undefined, { style: 'currency', currency: paymentDashboard.currency || 'CNY' }).format(0)
  return amounts.map(([currency, amount]) => new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)).join(' / ')
}

function updatePrimaryCardSpotlight(event: PointerEvent) {
  const card = event.currentTarget as HTMLElement
  const bounds = card.getBoundingClientRect()
  card.style.setProperty('--spotlight-x', `${event.clientX - bounds.left}px`)
  card.style.setProperty('--spotlight-y', `${event.clientY - bounds.top}px`)
  card.style.setProperty('--spotlight-opacity', '1')
}

function hidePrimaryCardSpotlight(event: PointerEvent) {
  const card = event.currentTarget as HTMLElement
  card.style.setProperty('--spotlight-opacity', '0')
}
const getUserLabel = (item: UserSpendingRankingItem) => item.email?.trim() || `用户 #${item.user_id}`
const goToUserUsage = (userId: number) => void router.push({ path: '/admin/usage', query: { user_id: String(userId), start_date: startDate.value, end_date: endDate.value } })
const updateDateRange = () => {
  const end = new Date()
  const start = new Date(end)
  start.setDate(start.getDate() - (timeRange.value === 'today' ? 0 : timeRange.value === '7d' ? 6 : 29))
  startDate.value = formatLocalDate(start)
  endDate.value = formatLocalDate(end)
}
const getDailyTrendStartDate = () => {
  const start = new Date()
  start.setDate(start.getDate() - 29)
  return formatLocalDate(start)
}

const loadSnapshot = async () => {
  chartsLoading.value = true
  if (!stats.value) loading.value = true
  try {
    const response = await adminAPI.dashboard.getSnapshotV2({ start_date: startDate.value, end_date: endDate.value, granularity: granularity.value, include_stats: true, include_consumption_revenue: false, include_trend: true, include_model_stats: true, include_group_stats: false, include_users_trend: true, users_trend_limit: 10 })
    stats.value = response.stats || null
    trendData.value = response.trend || []
    modelStats.value = response.models || []
    userTrend.value = response.users_trend || []
  } catch (error) {
    stats.value = null
    trendData.value = []
    modelStats.value = []
    userTrend.value = []
    console.error('Failed to load admin dashboard snapshot:', error)
  } finally {
    loading.value = false
    chartsLoading.value = false
  }
}
const loadConsumptionRevenue = async () => {
  const date = endDate.value
  if (date === consumptionRevenueDate && consumptionRevenueLoading.value) return
  if (date !== consumptionRevenueDate) consumptionRevenue.value = null
  consumptionRevenueDate = date
  consumptionRevenueLoading.value = true
  try {
    const result = await adminAPI.dashboard.getTodayConsumptionRevenue()
    if (date !== consumptionRevenueDate) return
    consumptionRevenue.value = result
    consumptionRevenueFailed.value = false
  } catch (error) {
    if (date !== consumptionRevenueDate) return
    consumptionRevenueFailed.value = true
    console.error('Failed to load today consumption revenue:', error)
  } finally {
    if (date === consumptionRevenueDate) consumptionRevenueLoading.value = false
  }
}
const loadRanking = async () => {
  rankingLoading.value = true
  try {
    const response = await adminAPI.dashboard.getUserSpendingRanking({ start_date: startDate.value, end_date: endDate.value, limit: 6 })
    rankingItems.value = response.ranking || []
  } catch (error) {
    rankingItems.value = []
    console.error('Failed to load user ranking:', error)
  } finally {
    rankingLoading.value = false
  }
}
const loadDailyTrend = async () => {
  dailyTrendLoading.value = true
  try {
    const response = await adminAPI.dashboard.getUsageTrend({
      start_date: getDailyTrendStartDate(),
      end_date: formatLocalDate(new Date()),
      granularity: 'day'
    })
    dailyTrendData.value = response.trend || []
  } catch (error) {
    dailyTrendData.value = []
    console.error('Failed to load daily token trend:', error)
  } finally {
    dailyTrendLoading.value = false
  }
}
const loadPaymentStats = async () => {
  paymentStatsLoading.value = true
  try {
    const response = await adminPaymentAPI.getDashboard()
    paymentStats.value = response.data
  } catch (error) {
    paymentStats.value = null
    console.error('Failed to load payment dashboard stats:', error)
  } finally {
    paymentStatsLoading.value = false
  }
}
const loadDashboard = () => {
  updateDateRange()
  void loadSnapshot()
  void loadConsumptionRevenue()
  void loadRanking()
  void loadDailyTrend()
  void loadPaymentStats()
}
const applyTimeRange = () => loadDashboard()

onMounted(loadDashboard)
</script>

<style scoped>
.dashboard-page {
  --dashboard-ink: #112146;
  --dashboard-muted: #7f8ca5;
  --dashboard-line: #e4ebf5;
  --dashboard-blue: #347cff;
  --dashboard-surface: #ffffff;
  min-height: calc(100vh - 126px);
  padding: 10px 0 26px;
  color: var(--dashboard-ink);
  font-variant-numeric: tabular-nums;
}
.dashboard-header { display:flex; align-items:flex-start; justify-content:space-between; gap:24px; margin:0 0 22px; }
.dashboard-header h1 { margin:0; color:var(--dashboard-ink); font-size:30px; font-weight:760; letter-spacing:-.05em; line-height:1.15; }
.dashboard-header h1 span { font-size:.7em; letter-spacing:0; }
.dashboard-header p { margin:8px 0 0; color:var(--dashboard-muted); font-size:13px; }
.dashboard-actions { display:flex; align-items:center; gap:10px; flex-shrink:0; }
.refresh-button { display:inline-flex; align-items:center; gap:8px; height:40px; border:1px solid var(--dashboard-line); border-radius:10px; background:var(--dashboard-surface); color:#53627d; padding:0 13px; box-shadow:0 4px 12px rgba(28,56,112,.035); font-size:13px; font-weight:650; }
.refresh-button { cursor:pointer; transition:background .16s ease, border-color .16s ease, transform .16s ease; }
.refresh-button:hover:not(:disabled) { border-color:#bfd3fc; background:#f6f9ff; transform:translateY(-1px); }
.refresh-button:disabled { cursor:wait; opacity:.66; }
.hero-metrics { display:grid; grid-template-columns:1.18fr .9fr .9fr; gap:16px; }
.hero-card { position:relative; min-height:174px; overflow:hidden; border:1px solid var(--dashboard-line); border-radius:16px; background:var(--dashboard-surface); padding:24px; box-shadow:0 10px 28px rgba(27,59,113,.055); }
.hero-card > span { display:block; color:#61708a; font-size:13px; font-weight:650; }
.hero-card strong { display:block; margin:8px 0 9px; color:var(--dashboard-ink); font-size:31px; font-weight:760; letter-spacing:-.045em; line-height:1; }
.hero-card small { color:var(--dashboard-muted); font-size:12px; }
.cost-breakdown { display:flex; flex-wrap:wrap; gap:4px 12px; font-variant-numeric:tabular-nums; }
.cost-breakdown__link { color:#ccfbf1; text-decoration:underline; text-underline-offset:3px; }
.cost-breakdown__actual { color:#bbf7d0; }
.cost-breakdown__account { color:#fed7aa; }
.cost-breakdown__standard { color:#e2e8f0; }
.hero-card--primary { --spotlight-x:-200px; --spotlight-y:-200px; --spotlight-opacity:0; isolation:isolate; border-color:rgba(141,184,255,.76); background:linear-gradient(118deg,rgba(52,124,255,.88) 0%,rgba(76,158,246,.72) 52%,rgba(111,207,224,.62) 100%); box-shadow:0 15px 34px rgba(66,135,232,.2),inset 0 1px rgba(255,255,255,.38); backdrop-filter:blur(14px) saturate(122%); transition:border-color .24s ease,box-shadow .24s ease; }
.hero-card--primary::after { position:absolute; z-index:0; inset:0; background:radial-gradient(circle 150px at var(--spotlight-x) var(--spotlight-y),rgba(255,255,255,.32) 0%,rgba(191,231,255,.14) 44%,transparent 76%); content:""; opacity:var(--spotlight-opacity); transition:opacity .22s ease; pointer-events:none; }
.hero-card--primary > * { position:relative; z-index:1; }
.hero-card--primary:hover { border-color:rgba(186,224,255,.96); box-shadow:0 18px 40px rgba(45,117,221,.25),inset 0 1px rgba(255,255,255,.48); }
.hero-card--primary > span,.hero-card--primary small,.hero-card--primary strong { color:#fff; }
.operation-strip { display:grid; grid-template-columns:repeat(6,minmax(0,1fr)); margin:16px 0; overflow:hidden; border:1px solid var(--dashboard-line); border-radius:15px; background:var(--dashboard-surface); box-shadow:0 8px 20px rgba(28,56,104,.035); }
.strip-item { display:flex; align-items:center; min-width:0; gap:10px; padding:15px 14px; border-right:1px solid var(--dashboard-line); }
.strip-item:last-child { border-right:0; }
.strip-icon { display:grid; width:34px; height:34px; flex:0 0 auto; place-items:center; border-radius:50%; background:#edf4ff; color:var(--dashboard-blue); }
.strip-item p,.strip-item strong,.strip-item small { display:block; margin:0; }
.strip-item p { min-width:0; color:#8190a9; font-size:10px; line-height:1.3; }
.strip-item strong { overflow:hidden; margin:2px 0; color:#243457; font-size:17px; font-weight:760; line-height:1.1; text-overflow:ellipsis; white-space:nowrap; }
.strip-item small { color:#8a9ab4; font-size:10px; }
.dashboard-grid { display:grid; grid-template-columns:1.18fr .92fr .92fr; gap:16px; }
.dashboard-card { min-width:0; min-height:254px; border:1px solid var(--dashboard-line); border-radius:16px; background:var(--dashboard-surface); padding:20px; box-shadow:0 8px 22px rgba(28,56,104,.04); }
.dashboard-trends-row { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:16px; margin-top:16px; }
.daily-token-trend-card,.user-trend-card { min-height:0; }
.card-heading { display:flex; align-items:flex-start; justify-content:space-between; gap:12px; }
.card-heading h2 { margin:0; color:#253556; font-size:15px; font-weight:760; letter-spacing:-.025em; }
.card-heading p { margin:5px 0 0; color:var(--dashboard-muted); font-size:11px; }
.card-heading a { color:var(--dashboard-blue); font-size:11px; font-weight:700; text-decoration:none; white-space:nowrap; }
.model-list { display:grid; gap:15px; margin-top:20px; }
.model-row { display:grid; grid-template-columns:minmax(0,1fr) 31px auto; align-items:center; gap:8px; }
.model-row strong { display:block; overflow:hidden; color:#3a4964; font-size:11px; font-weight:650; text-overflow:ellipsis; white-space:nowrap; }
.model-row span { display:block; height:7px; margin-top:7px; overflow:hidden; border-radius:999px; background:#edf1f7; }
.model-row i { display:block; height:100%; border-radius:inherit; background:linear-gradient(90deg,#2974fc,#58a6f2); }
.model-row:nth-child(2) i { background:linear-gradient(90deg,#1dbe9f,#59c6b7); }
.model-row:nth-child(3) i { background:linear-gradient(90deg,#8c65ef,#b293fc); }
.model-row:nth-child(4) i { background:linear-gradient(90deg,#ffac20,#ffc64b); }
.model-row em,.model-row b { color:#7b89a2; font-size:10px; font-style:normal; text-align:right; white-space:nowrap; }
.model-row b { color:#55647c; font-weight:650; }
.compact-empty,.compact-loading { display:grid; min-height:174px; place-items:center; color:var(--dashboard-muted); font-size:12px; text-align:center; }
.recent-list { margin-top:13px; }
.recent-row { display:grid; width:100%; grid-template-columns:24px minmax(0,1fr) auto auto; align-items:center; gap:8px; border:0; border-bottom:1px solid #edf1f7; background:transparent; padding:8px 0; color:inherit; cursor:pointer; font:inherit; text-align:left; }
.recent-row:last-child { border-bottom:0; }
.recent-row:hover strong { color:var(--dashboard-blue); }
.model-mark { display:grid; width:21px; height:21px; place-items:center; border-radius:6px; background:#eef4ff; color:#4b82ef; font-size:10px; font-weight:760; }
.recent-row strong { overflow:hidden; color:#40506a; font-size:11px; font-weight:650; text-overflow:ellipsis; white-space:nowrap; }
.recent-row > span:not(.model-mark),.recent-row time { color:#8390a6; font-size:10px; white-space:nowrap; }
.dashboard-state { display:grid; min-height:330px; place-content:center; justify-items:center; gap:10px; color:var(--dashboard-muted); }
.dashboard-state--error strong { color:var(--dashboard-ink); font-size:17px; }
.dashboard-state--error .refresh-button { margin-top:4px; }
@media (max-width:1180px) { .dashboard-grid { grid-template-columns:1fr 1fr; }.recent-card { grid-column:span 2; }.operation-strip { grid-template-columns:repeat(3,1fr); }.strip-item:nth-child(3) { border-right:0; }.strip-item:nth-child(-n+3) { border-bottom:1px solid var(--dashboard-line); } }
@media (max-width:760px) { .dashboard-page { padding-top:0; }.dashboard-header { flex-direction:column; gap:16px; }.dashboard-header h1 { font-size:27px; }.dashboard-actions { width:100%; }.refresh-button { flex:1; justify-content:center; }.hero-metrics,.dashboard-grid,.dashboard-trends-row { grid-template-columns:1fr; }.operation-strip { grid-template-columns:1fr 1fr; }.strip-item { border-bottom:1px solid var(--dashboard-line); }.strip-item:nth-child(2n) { border-right:0; }.recent-card { grid-column:auto; } }
@media (prefers-reduced-motion:reduce) { .hero-card--primary,.hero-card--primary::after { transition:none; } }
.dark .dashboard-page { --dashboard-ink:#eef4ff; --dashboard-muted:#9aa9c3; --dashboard-line:rgba(152,180,224,.16); --dashboard-surface:#0e192b; }
.dark .hero-card:not(.hero-card--primary),.dark .operation-strip,.dark .dashboard-card,.dark .refresh-button { background:#0e192b; }
.dark .hero-card strong,.dark .strip-item strong,.dark .card-heading h2,.dark .recent-row strong { color:#eef4ff; }
.dark .hero-card--primary { border-color:rgba(124,185,255,.72); background:linear-gradient(118deg,#255fc8 0%,#2c82d2 52%,#277c94 100%); box-shadow:0 16px 38px rgba(17,76,164,.32),inset 0 1px rgba(255,255,255,.26); }
.dark .hero-card--primary > span { color:#f5f9ff; }
.dark .hero-card--primary strong { color:#fff; text-shadow:0 2px 12px rgba(3,19,48,.3); }
.dark .hero-card--primary .cost-breakdown__actual { color:#a7f3d0; }
.dark .hero-card--primary .cost-breakdown__account { color:#fed7aa; }
.dark .hero-card--primary .cost-breakdown__standard { color:#e8eef8; }
.dark .recent-row { border-color:rgba(152,180,224,.13); }
.dark .model-row span,.dark .model-mark,.dark .strip-icon { background:rgba(77,132,224,.14); }
</style>
