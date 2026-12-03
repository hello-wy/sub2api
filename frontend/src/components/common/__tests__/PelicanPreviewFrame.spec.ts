import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import PelicanPreviewFrame from '../PelicanPreviewFrame.vue'

it('hands each result once to the ready sandbox belonging to that frame', async () => {
  const wrapper = mount(PelicanPreviewFrame, { attachTo: document.body, props: { html: 'first result' } })
  try {
    const frame = () => wrapper.get('iframe').element as HTMLIFrameElement
    const first = frame().contentWindow!
    const port = { postMessage: vi.fn(), close: vi.fn() }
    const ready = (source: Window, origin = 'null') => {
      window.dispatchEvent(new MessageEvent('message', {
        source, origin, data: 'pelican-preview-ready', ports: [port as unknown as MessagePort],
      }))
    }
    expect(frame().getAttribute('src')).toBe('/api/v1/pelican-preview')
    expect(frame().hasAttribute('srcdoc')).toBe(false)
    expect(frame().getAttribute('sandbox')).toBe('allow-scripts')
    ready(window)
    ready(first, window.location.origin)
    expect(port.postMessage).not.toHaveBeenCalled()
    ready(first)
    ready(first)
    expect(port.postMessage.mock.calls).toEqual([['first result']])
    await wrapper.setProps({ html: 'second result' })
    ready(first)
    ready(frame().contentWindow!)
    expect(port.postMessage.mock.calls).toEqual([['first result'], ['second result']])
  } finally {
    wrapper.unmount()
  }
})
