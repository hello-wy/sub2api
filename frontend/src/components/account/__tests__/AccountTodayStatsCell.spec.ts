import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import AccountTodayStatsCell from '../AccountTodayStatsCell.vue'

describe('AccountTodayStatsCell cache hit rate', () => {
  const stats = { requests: 2, tokens: 200, cost: 1 }

  it.each([
    [0.355, '35.5%'],
    [0, '0%'],
    [undefined, '—']
  ])('formats the ratio %s', (rate, expected) => {
    const i18n = createI18n({
      legacy: false,
      locale: 'zh-CN',
      messages: {
        'zh-CN': {
          admin: { accounts: { stats: { requests: '请求', tokens: 'Token' } } },
          usage: { cacheHitRate: '缓存命中率', accountBilled: '账号费用' }
        }
      }
    })
    const cell = mount(AccountTodayStatsCell, {
      props: { stats: { ...stats, cache_hit_rate: rate } },
      global: { plugins: [i18n] }
    })

    expect(cell.text()).toContain(`缓存命中率:${expected}`)
  })
})
