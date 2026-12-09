import { onBeforeUnmount, onMounted, ref } from 'vue'

// 响应式判断是否手机宽度（<768px），供各页面切换「表格 / 卡片列表」
export function useIsMobile(breakpoint = 768) {
  const isMobile = ref(false)

  const update = () => {
    // 某些手机 WebView 在内容溢出时会「缩小适配」，innerWidth 会突然变大，
    // 这里取 innerWidth 与屏幕宽度较小者，保证仍然按手机渲染
    const screenW = window.screen?.width || breakpoint
    const w = Math.min(window.innerWidth || breakpoint, screenW)
    isMobile.value = w < breakpoint
  }

  onMounted(() => {
    update()
    window.addEventListener('resize', update, { passive: true })
    window.addEventListener('orientationchange', update, { passive: true })
    window.visualViewport?.addEventListener('resize', update, { passive: true })
  })

  onBeforeUnmount(() => {
    window.removeEventListener('resize', update)
    window.removeEventListener('orientationchange', update)
    window.visualViewport?.removeEventListener('resize', update)
  })

  return isMobile
}
