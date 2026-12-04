import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import type { WindowStats } from '@/types'
import AccountTodayStatsCell from '../AccountTodayStatsCell.vue'

const baseStats: WindowStats = {
  requests: 10,
  tokens: 1000,
  cost: 1,
  standard_cost: 1,
  user_cost: 1
}

const mountCell = (stats: WindowStats) => mount(AccountTodayStatsCell, {
  props: { stats },
  global: { plugins: [createI18n({
    legacy: false,
    locale: 'zh-CN',
    messages: {
      'zh-CN': {
        admin: { accounts: { stats: { requests: '请求', tokens: 'Token', upstreamErrors: '上游错误' } } },
        usage: { cacheHitRate: '缓存命中率', accountBilled: '账号费用', userBilled: '用户费用' }
      }
    }
  })] }
})

describe('AccountTodayStatsCell upstream errors', () => {
  it('highlights a non-zero upstream error count', () => {
    const row = mountCell({ ...baseStats, upstream_errors: 12 }).get('[data-testid="today-upstream-errors"]')
    expect(row.text()).toContain('上游错误')
    expect(row.text()).toContain('12')
    expect(row.find('.text-red-600').exists()).toBe(true)
  })

  it('shows zero without highlighting', () => {
    const row = mountCell({ ...baseStats, upstream_errors: 0 }).get('[data-testid="today-upstream-errors"]')
    expect(row.text()).toContain('0')
    expect(row.find('.text-red-600').exists()).toBe(false)
  })

  it('hides the row when the backend omits the count', () => {
    expect(mountCell(baseStats).find('[data-testid="today-upstream-errors"]').exists()).toBe(false)
    expect(
      mountCell({ ...baseStats, upstream_errors: null }).find('[data-testid="today-upstream-errors"]').exists()
    ).toBe(false)
  })
})

describe('AccountTodayStatsCell cache hit rate', () => {
  it.each([
    [0.355, '35.5%'],
    [0, '0%'],
    [undefined, '—']
  ])('formats the ratio %s', (rate, expected) => {
    const cell = mountCell({ ...baseStats, cache_hit_rate: rate })
    expect(cell.text()).toContain('缓存命中率:' + expected)
  })
})
